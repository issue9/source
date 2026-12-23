source
[![Go](https://github.com/issue9/source/workflows/Go/badge.svg)](https://github.com/issue9/source/actions?query=workflow%3AGo)
[![license](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=flat)](https://opensource.org/licenses/MIT)
[![codecov](https://codecov.io/gh/issue9/source/branch/master/graph/badge.svg)](https://codecov.io/gh/issue9/source)
![Go version](https://img.shields.io/github/go-mod/go-version/issue9/source)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/issue9/source)](https://pkg.go.dev/github.com/issue9/source)
======

source 模块提供了一些与源码相关的功能

- `codegen` 包提供输出并格式化 Go 源代码、根据模板生成代码以及生成类型定义等功能；
- CurrentFile 相当于部分语言的 `__FILE__`；
- CurrentDir 相当于部分语言的 `__DIR__`；
- CurrentPath 相当于部分语言的 `__DIR__ + "/" + path`；
- CurrentLine 相当于部分语言的 `__LINE__`；
- CurrentFunction 相当于部分语言的 `__FUNCTION__`；
- CurrentLocation 返回调用者当前的位置信息；
- Stack 与 DumpStack 返回或输出调用者的堆栈信息；
- ModFile 文件或目录 p 所在模块的 go.mod 内容；
- ModDir 向上查找 p 所在的目录的 go.mod；
- PkgPath 文件或目录 p 所在 Go 文件的导出路径；
- PkgSourceDir 查找包 pkgPath 的源码目录；

安装
----

```bash
go get github.com/issue9/source
```

版权
----

本项目采用 [MIT](http://opensource.org/licenses/MIT) 开源授权许可证，完整的授权说明可在 [LICENSE](LICENSE) 文件中找到。
