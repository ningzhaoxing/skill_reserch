// Package backend 提供基于本地文件系统的 skill.Backend 实现。
// 扫描 baseDir 下的一级子目录，查找包含 SKILL.md 的目录作为 Skill。
package backend

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/cloudwego/eino/adk/middlewares/skill"
)

const skillFileName = "SKILL.md"

// LocalBackend 实现 skill.Backend 接口，从本地文件系统读取 Skill
type LocalBackend struct {
	baseDir string
}

// NewLocalBackend 创建基于本地文件系统的 Skill Backend。
// baseDir 是 skills 根目录，其下每个包含 SKILL.md 的子目录视为一个 Skill。
func NewLocalBackend(baseDir string) (*LocalBackend, error) {
	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve baseDir %q: %w", baseDir, err)
	}
	return &LocalBackend{baseDir: abs}, nil
}

// List 列出所有可用 Skill 的 FrontMatter（仅 name + description）
func (b *LocalBackend) List(_ context.Context) ([]skill.FrontMatter, error) {
	skills, err := b.scan()
	if err != nil {
		return nil, err
	}
	matters := make([]skill.FrontMatter, len(skills))
	for i, s := range skills {
		matters[i] = s.FrontMatter
	}
	return matters, nil
}

// Get 根据 name 返回完整的 Skill（含 SKILL.md 正文内容）
func (b *LocalBackend) Get(_ context.Context, name string) (skill.Skill, error) {
	skills, err := b.scan()
	if err != nil {
		return skill.Skill{}, err
	}
	for _, s := range skills {
		if s.Name == name {
			return s, nil
		}
	}
	return skill.Skill{}, fmt.Errorf("skill %q not found", name)
}

// scan 扫描 baseDir 下所有子目录，加载 SKILL.md
func (b *LocalBackend) scan() ([]skill.Skill, error) {
	entries, err := os.ReadDir(b.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read skills dir %q: %w", b.baseDir, err)
	}

	var skills []skill.Skill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		skillPath := filepath.Join(b.baseDir, entry.Name(), skillFileName)
		s, err := loadSkillFile(skillPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue // 没有 SKILL.md 的目录跳过
			}
			return nil, fmt.Errorf("failed to load %q: %w", skillPath, err)
		}
		skills = append(skills, s)
	}
	return skills, nil
}

// loadSkillFile 解析单个 SKILL.md 文件
func loadSkillFile(path string) (skill.Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return skill.Skill{}, err
	}

	fm, content, err := parseFrontmatter(data)
	if err != nil {
		return skill.Skill{}, fmt.Errorf("parse frontmatter in %q: %w", path, err)
	}

	return skill.Skill{
		FrontMatter:   fm,
		Content:       strings.TrimSpace(content),
		BaseDirectory: filepath.Dir(path),
	}, nil
}

// parseFrontmatter 从 Markdown 内容提取 YAML frontmatter 和正文
func parseFrontmatter(content []byte) (skill.FrontMatter, string, error) {
	content = bytes.TrimSpace(content)
	const delim = "---"

	if !bytes.HasPrefix(content, []byte(delim)) {
		return skill.FrontMatter{}, "", fmt.Errorf("file does not start with ---")
	}

	rest := content[len(delim):]
	endIdx := bytes.Index(rest, []byte("\n"+delim))
	if endIdx == -1 {
		return skill.FrontMatter{}, "", fmt.Errorf("frontmatter closing --- not found")
	}

	yamlData := bytes.TrimSpace(rest[:endIdx])
	body := string(rest[endIdx+len("\n"+delim):])
	if strings.HasPrefix(body, "\n") {
		body = body[1:]
	}

	var fm skill.FrontMatter
	if err := yaml.Unmarshal(yamlData, &fm); err != nil {
		return skill.FrontMatter{}, "", fmt.Errorf("yaml unmarshal: %w", err)
	}

	return fm, body, nil
}
