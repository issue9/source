// SPDX-FileCopyrightText: 2020-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package codegen 简单的代码生成工具
package codegen

import (
	"bytes"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"text/template"
)

// FileHeader 返回一个适用 Go 语言的警告文件头内容
func FileHeader(name string) string {
	return fmt.Sprintf("// 当前文件由 %s 生成，请勿手动编辑！\n\n", name)
}

// Dump 格式化并输出 Go 源码到 path
func Dump(path string, content []byte, mode fs.FileMode) error {
	src, err := format.Source(content)
	if err != nil {
		return err
	}
	return os.WriteFile(path, src, mode)
}

// DumpFromTemplate 根据模板内容生成代码
func DumpFromTemplate(path, tpl string, data any, mode fs.FileMode) error {
	t, err := template.New("codegen").Parse(tpl)
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}
	if err := t.Execute(buf, data); err != nil {
		return err
	}
	return Dump(path, buf.Bytes(), mode)
}

// DumpFromTemplateFile 根据 tplFile 指向的模板内容生成代码
func DumpFromTemplateFile(path string, tplFile string, data any, mode fs.FileMode) error {
	b, err := os.ReadFile(tplFile)
	if err != nil {
		return err
	}

	return DumpFromTemplate(path, string(b), data, mode)
}
