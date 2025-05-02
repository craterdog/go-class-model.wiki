<img src="https://craterdog.com/images/CraterDog.png" width="30%">

## Overview
This `github` project defines—and helps enforce—a class-based programming model
that sits on top of the base Go programming language constructs like `type`,
`struct`, `interface`, and `func`.  The Go programming language itself is fairly
simple and runs efficiently on most platforms.  But it is a low-level language
like C—so defining a higher-level, class-based model makes it easier to write and
maintain good Go code.

This class-based model follows the same
[Coding Conventions](https://github.com/craterdog/go-development-tools/wiki/Coding-Conventions)
that are used in all _Crater Dog Technologies™_ (aka "craterdog") Go github
projects.

### Class-Based Model
In a class-based model, each _class_ represents a type of object, and
_instances_ of the class are all objects of that type.  A _method_ is a
function that operates on _either_ a class, or on a single instance of a class.
Both classes and instances of classes are accessed by reference through abstract
interfaces.  These interfaces are declared in a `package_api.go` file located in
the package directory for the classes and are exported by that package.  The
concrete implementation of each class is stored in its own file within the
package directory.

![Go Module](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Go%20Module.jpg)

⚠️  Note, the filename for each class is _UpperCamelCase_ to match the class
name which differs from the Go naming conventions.  This allows for consistent
naming of classes.

Each Go module consists of a set of packages each with its own directory.  We
add a `module_api.go` file to the root directory which "promotes" the
package-level exports to the module-level.  The `module_api.go` file,
`package_api.go` files, and each of the concrete class implementation files
follow the [coding conventions](https://github.com/craterdog/go-development-tools/wiki/Coding-Conventions) referenced above.

The classes defined in this `github`
[project](https://github.com/craterdog/go-class-model) can be used to
_parse_, _validate_ and _format_ your `package_api.go` files to ensure that they
conform to the craterdog coding conventions.

### Code Generation
Many of these files can be automatically generated during the development
process.  The generator classes—in a separate `github` project—use code
templates that are compliant with the coding conventions and significantly speed
up the development process.  For a detailed look at the code generation
capabilities click
[here](https://github.com/craterdog/go-development-tools/wiki).

### Getting Started
Before you can take advantage of the code generation you will need to define a
`package_api.go` file containing the class model for each package.

![Model Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Model%20Reformatting.jpg)

Once you have defined a class model in a `package_api.go` file, this project can be
used to parse, validate and reformat it.

```go
import (
	mod "github.com/craterdog/go-class-model/v7"
	uti "github.com/craterdog/go-missing-utilities/v7"
	osx "os"
)

// Read in the class model.
var packageName = "example"
var modelFile = "./" + packageName + "/package_api.go"
var source = uti.ReadFile(modelFile)

// Parse the class model into its abstract syntax tree (AST).
var model = mod.ParseSource(source)

// Validate the class model.
mod.ValidateModel(model)

// Format the class model.
source = mod.FormatModel(model)

// Write back out the canonically class model.
uti.WriteFile(modelFile, source)
```

The "sidebar" in the upper right corner [↗️](Home) of your screen provides quick
access to these topics including an example `package_api.go` file.

### Under the Covers
The package structure for this `github` project is as follows:
![Package Structure](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Packages.jpg)

The class model for the `grammar` package is:
![Grammar Package](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Grammar.jpg)

And the default constructors and global functions for the `module` package are:
![Module Package](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Module.jpg)

