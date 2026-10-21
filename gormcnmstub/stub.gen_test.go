// Package gormcnmstub tests validate code generation operations used in stub wrapper creation
// Auto verifies generated code correctness and AST manipulation patterns
// Tests cover stub generation, reflection-based code creation, and syntax validation
//
// gormcnmstub 测试包验证存根包装创建中使用的代码生成操作
// 自动验证生成代码的正确性和 AST 操作模式
// 测试涵盖存根生成、基于反射的代码创建和语法验证
package gormcnmstub

import (
	"testing"

	"github.com/yylego/must"
	"github.com/yylego/runpath"
	"github.com/yylego/runpath/runtestpath"
	"github.com/yylego/sure/cls_stub_gen"
	"github.com/yylego/syntaxgo"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/syntaxgo/syntaxgo_reflect"
)

// TestGen regenerates stub.gen.go, the package-scope wrapping of the stub methods
// The tag leaves the artifact out, so this run gets through even once a past artifact stops compiling
// stub_test.go states the matching constraint, since it names the generated API and a tagged run compiles the whole test package
// See sure.DirectiveSkipGenerate
//
// TestGen 重新生成 stub.gen.go，即那些存根方法的包作用域包装
// 标签会把产物排除在外，于是上一轮产物编译不过时这一趟照样跑得起来
// stub_test.go 也写了同一道约束，因为它用到了生成出来的 API，而带标签跑测试时整个测试包都要编译
// 参见 sure.DirectiveSkipGenerate
//
//go:generate go test -run ^TestGen$ -tags=sure_generate
func TestGen(t *testing.T) {
	packageName := syntaxgo_reflect.GetPkgNameV4(stub)
	must.Equals("gormcnm", packageName)

	cfg := &cls_stub_gen.StubGenConfig{
		SourceRootPath:    runpath.PARENT.UpTo(2, packageName),
		TargetPackageName: syntaxgo.CurrentPackageName(),
		ImportOptions:     syntaxgo_ast.NewPackageImportOptions(),
		OutputPath:        runtestpath.SrcPath(t),
		AllowFileCreation: false,
	}

	param := cls_stub_gen.NewStubParam(stub, "stub")
	cls_stub_gen.GenerateStubs(cfg, param)
}
