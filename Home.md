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

![Go Module](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/GoModule.jpg)

⚠️  Note, the filename for each class is _UpperCamelCase_ to match the class
name which differs from the Go naming conventions.  This allows for consistent
naming of classes.

Each Go module consists of a set of packages each with its own directory.  We
add a `module_api.go` file to the root directory which "promotes" the
package-level exports to the module-level.  The `module_api.go` file,
`package_api.go` files, and each of the concrete class implementation files
follow the [coding conventions](https://github.com/craterdog/go-development-tools/wiki/Coding-Conventions) referenced above.

The classes defined in this project can be used to _parse_, _validate_ and
_format_ your `package_api.go` files to ensure that they conform to the
coding conventions.

### Code Generation
Many of these files can be automatically generated during the development
process.  The generator classes—in a separate `github` project—use code
templates that are compliant with the coding conventions and significantly speed
up the development process.  For a detailed look at the code generation
capabilities click
[here](https://github.com/craterdog/go-development-tools/wiki).

### Getting Started
Before you can take advantage of any automatic code generation you will need to
define a `<package>/package_api.go` file containing the package API class
definitions for your package.  To view an example of a `package_api.go` file,
click on the link listed in the side bar in the upper right corner [↗️](Home) of
this page.

![Model Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/ModelReformatting.jpg)

This project can be used to parse, validate and reformat the `package_api.go`
file.

Once you have defined your package API definition in the `package_api.go` file,
you can generate skeleton class implementations for each class using the
`go-development-tools` command-line programs defined
[here](https://github.com/craterdog/go-development-tools/wiki).

### Under the Covers
The package structure for this `github` project is as follows:

![Package Structure](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/PackageModel.jpg)

The class model for the `grammar` package is:

![Grammar Package](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/GrammarClassModel.jpg)

And the default constructors and global functions for the `module` package are:

![Module Package](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/ModuleClassModel.jpg)

