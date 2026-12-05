// Package lint —— manifest schema v1 静态闸（specs/system-import.md §3 六判据，
// BIZ-WF-1 validating 相 / op lint-manifest 的实现核心）。
// 判据全部机械判定；拒绝=显式列缺失段/坏行，不静默（impl/business-console.md guarantees）。
package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Finding 一条判定结果（level=error|warn）。
type Finding struct {
	Level   string `json:"level"`
	Gate    string `json:"gate"`
	Message string `json:"message"`
}

// Manifest schema v1 五段的最小结构（只取判据所需字段）。
type Manifest struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name    string   `yaml:"name"`
		Scope   string   `yaml:"scope"`
		Domains []string `yaml:"domains"`
	} `yaml:"metadata"`
	Spec struct {
		Goal   string `yaml:"goal"`
		Origin struct {
			Repo   string `yaml:"repo"`
			Layout string `yaml:"layout"`
			Role   string `yaml:"role"`
		} `yaml:"origin"`
		Deploy            map[string]any   `yaml:"deploy"`
		Docs              []DocEntry       `yaml:"docs"`
		Workflows         []map[string]any `yaml:"workflows"`
		Pages             []map[string]any `yaml:"pages"`
		UserSystemBinding map[string]any   `yaml:"userSystemBinding"`
		Permissions       struct {
			Profile    string           `yaml:"profile"`
			Gates      []string         `yaml:"gates"`
			Exemptions []ExemptionEntry `yaml:"exemptions"`
			Rules      map[string]any   `yaml:"rules"`
		} `yaml:"permissions"`
		Retired bool `yaml:"retired"`
	} `yaml:"spec"`
}

// DocEntry docs 段一条。
type DocEntry struct {
	Path       string   `yaml:"path"`
	DocType    string   `yaml:"docType"`
	Importance int      `yaml:"importance"`
	Tags       []string `yaml:"tags"`
}

// ExemptionEntry 豁免一条（SI-A5：逐条带 reason+approvedBy）。
type ExemptionEntry struct {
	Gate       string `yaml:"gate"`
	Reason     string `yaml:"reason"`
	ApprovedBy string `yaml:"approvedBy"`
}

var kebabRe = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
var validDomains = map[string]bool{"core": true, "business": true, "shared": true}

// LoadDocTypeRegistry 从 core/scheme.yaml 注册表读 docTypes 词表（SI-A2：
// 出现未注册词形=拒绝；不即兴造第二套词表）。registryPath 为 scheme.yaml 路径。
func LoadDocTypeRegistry(registryPath string) (map[string]bool, error) {
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		return nil, fmt.Errorf("docType 注册表不可读（CBS_SCHEME_REGISTRY=%s）: %w", registryPath, err)
	}
	var scheme struct {
		Spec struct {
			DocTypes []struct {
				Name string `yaml:"name"`
			} `yaml:"docTypes"`
		} `yaml:"spec"`
	}
	if err := yaml.Unmarshal(raw, &scheme); err != nil {
		return nil, fmt.Errorf("docType 注册表解析失败: %w", err)
	}
	if len(scheme.Spec.DocTypes) == 0 {
		return nil, fmt.Errorf("docType 注册表空（%s）", registryPath)
	}
	set := make(map[string]bool, len(scheme.Spec.DocTypes))
	for _, d := range scheme.Spec.DocTypes {
		set[d.Name] = true
	}
	return set, nil
}

// LoadManifest 读取并解析一份 manifest 文件（yaml → Manifest）。
func LoadManifest(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("manifest %s 不可读: %w", path, err)
	}
	var m Manifest
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("manifest %s 解析失败: %w", path, err)
	}
	return &m, nil
}

// Run 一步到位：LoadManifest + ManifestLint（CLI binary lintctl 的实现核心）。
func Run(manifestPath, repoRoot, registryFile string, registry map[string]bool) ([]Finding, error) {
	m, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	return ManifestLint(m, repoRoot, registryFile, registry), nil
}

// HasFrontmatter 判 markdown 是否带 frontmatter（--- 起始块）。
func HasFrontmatter(path string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	text := string(raw)
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return false, nil
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return true, nil
		}
	}
	return false, nil
}

// ManifestLint 六判据静态闸。repoRoot=origin.repo 本机检出根（docs 可达判据）；
// registry=docType 注册表；errors 全部显式列出。
func ManifestLint(m *Manifest, repoRoot, registryFile string, registry map[string]bool) []Finding {
	var fs []Finding
	errf := func(gate, format string, args ...any) {
		fs = append(fs, Finding{Level: "error", Gate: gate, Message: fmt.Sprintf(format, args...)})
	}

	// 闸1 schema 完整（SI-A1）
	if m.APIVersion != "biz/v1" {
		errf("schema", "apiVersion=%q 非 biz/v1", m.APIVersion)
	}
	if m.Kind != "SystemImport" {
		errf("schema", "kind=%q 非 SystemImport", m.Kind)
	}
	if m.Spec.Goal == "" || m.Spec.Origin.Repo == "" || m.Spec.Deploy == nil {
		errf("schema", "spec 缺段：goal/origin/deploy 必填")
	}
	if len(m.Spec.Docs) == 0 {
		errf("schema", "docs 段空=没东西可导入，拒绝（specs/system-import.md §2 缺席语义）")
	}

	// 闸2 命名（SI-A3）
	if !kebabRe.MatchString(m.Metadata.Name) {
		errf("naming", "name %q 非 kebab-case", m.Metadata.Name)
	}
	scope := m.Metadata.Scope
	if scope == "" {
		scope = m.Metadata.Name
	}
	if scope != m.Metadata.Name {
		errf("naming", "scope %q ≠ name %q（居住地=系统名）", scope, m.Metadata.Name)
	}
	for _, d := range m.Metadata.Domains {
		if !validDomains[d] {
			errf("naming", "domains 含非法域 %q（⊆ core|business|shared）", d)
		}
	}

	// 闸3 docs 可达 + frontmatter（SI-A4）
	for _, d := range m.Spec.Docs {
		if d.Path == "" {
			errf("docs", "docs 条目缺 path")
			continue
		}
		p := filepath.Join(repoRoot, d.Path)
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			errf("docs", "path %q 不可达（%s）", d.Path, p)
			continue
		}
		ok, ferr := HasFrontmatter(p)
		if ferr != nil {
			errf("docs", "path %q 读取失败: %v", d.Path, ferr)
		} else if !ok {
			errf("docs", "path %q 无 frontmatter", d.Path)
		}
	}

	// 闸4 docType 合法（SI-A2）
	for _, d := range m.Spec.Docs {
		if d.DocType == "" {
			errf("docType", "path %q 缺 docType", d.Path)
			continue
		}
		if !registry[d.DocType] {
			errf("docType", "docType %q 不在注册表（%s）——不即兴造第二套词表", d.DocType, registryFile)
		}
		if d.Importance < 0 || d.Importance > 100 {
			errf("docType", "path %q importance=%d 出 0-100 标度", d.Path, d.Importance)
		}
	}

	// 闸5 规则红线（SI-A5）
	if len(m.Spec.Permissions.Rules) > 0 {
		if _, has := m.Spec.Permissions.Rules["relax"]; has {
			errf("redline", "schema 含 rules.relax 放宽表达（R-BIZ-3）")
		}
	}
	for i, e := range m.Spec.Permissions.Exemptions {
		if e.Reason == "" || e.ApprovedBy == "" {
			errf("redline", "exemptions[%d]（gate=%s）缺 reason/approvedBy（逐条带理由+审批人）", i, e.Gate)
		}
	}

	// 闸6 角色受限（SI-A6）
	if m.Spec.Origin.Role == "mechanism-base" {
		if len(m.Spec.Pages) > 0 {
			errf("role", "role=mechanism-base 禁声明 pages 段（BIZ-REQ-007）")
		}
		if m.Spec.UserSystemBinding != nil {
			errf("role", "role=mechanism-base 禁声明 userSystemBinding 段（BIZ-REQ-007）")
		}
	}
	return fs
}

// AnyError findings 是否含 error 级。
func AnyError(fs []Finding) bool {
	for _, f := range fs {
		if f.Level == "error" {
			return true
		}
	}
	return false
}
