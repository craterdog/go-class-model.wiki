<img src="https://craterdog.com/images/CraterDog.png" width="50%">

## Overview
This `github` project defines—and helps enforce—[coding conventions](Coding-Conventions)
that are used in all _Crater Dog Technologies™_ (aka "craterdog") Go modules.
The Go programming language is fairly simple and runs efficiently on most
platforms.  But it is a low-level language like C—so we define a higher-level,
class-based model on top of the basic Go `type`, `struct`, `interface`, and
`func` language constructs to make it easier to write and maintain good Go code.

### Class-Based Model
In a class-based model, each _class_ represents a type of object, and
_instances_ of the class are all objects of that type.  A _method_ is a
function that operates on _either_ a class, or on a single instance of a class.
Both classes and instances of classes are accessed by reference through abstract
interfaces.  These interfaces are declared in a `Package.go` file located in
the package directory for the classes and are exported by that package.

![Go Module](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/GoModule.jpg)

Each Go module consists of a set of packages each with its own directory.  We
add a `Module.go` file to the root directory which "promotes" the package-level
exports to the module-level.

### Coding Conventions
The `Module.go` file, `Package.go` files, and each of the concrete class
implementation files follow the _Crater Dog Technologies™_ (aka "craterdog")
coding conventions documented [here](Coding-Conventions).  The classes defined in this
`github` [project](https://github.com/craterdog/go-class-model) can be used to
_parse_, _validate_ and _format_ your `Package.go` files to ensure that they
conform to the coding conventions.

### Code Generation
Many of these files can be automatically generated during the development
process.  The generator classes—in a separate `github` project—use code
templates that are compliant with the coding conventions and significantly speed
up the development process.  For a detailed look at the code generation
capabilities click
[here](https://github.com/craterdog/go-development-tools/wiki).

### Getting Started
Before you can take advantage of the code generation you will need to define the
`Package.go` files containing the class model for your project.  Once you have
defined these files, this `github` project can be used to parse, validate and
format your `Package.go` files each located in their own package directory under
the root directory.
```go
import (
	cla "github.com/craterdog/go-class-model/v5"
	osx "os"
)

// Read in the class model.
var packageName = "example"
var modelFile = "./" + packageName + "/Package.go"
var bytes, err = osx.ReadFile(modelFile)
if err != nil {
	panic(err)
}
var source = string(bytes)

// Parse the class model into its abstract syntax tree (AST).
var model = cla.ParseSource(source)

// Validate the class model.
cla.ValidateModel(model)

// Format the class model.
source = cla.FormatModel(model)

// Write back out the canonically class model.
bytes = []byte(source)
err = osx.WriteFile(modelFile, bytes, 0644)
if err != nil {
	panic(err)
}
```

The "sidebar" in the upper right corner [↗️](Home) of your screen provides quick
access to these topics including an example `Package.go` file.

### Under the Covers
The package structure for this `github` project is as follows:
![Package Structure](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Packages.jpg)

The class model for the `grammar` package is:
![Grammar Package](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Grammar.jpg)

And the universal constructors and global functions for the `module` package are:
![Module Package](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Module.jpg)

