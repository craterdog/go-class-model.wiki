<img src="https://craterdog.com/images/CraterDog.png" width="50%">

## Overview
This document defines the coding conventions and idioms that are used in all
_Crater Dog Technologies™_ (aka "craterdog") Go modules.  It also describes how
to use a code generation tool to generate the concrete class implementations for
each abstract class declared in a `Package.go` file for the Go package providing
the classes.

The Go programming language is fairly simple and runs efficiently on most
platforms. But it is a low-level language like C—so we define a higher-level,
class-based model on top of the basic Go _type_, _interface_, _method_ and
_function_ language constructs to make it easier to write and maintain good Go
code.

### Class-Based Model
In a class-based model, each _class_ represents a type of object, and
_instances_ of the class are all objects of that type.  A _method_ is a
function that operates on _either_ a class, or a single instance of a class.
Both classes and instances of classes are accessed by reference through abstract
interfaces.  These interfaces are declared in a `Package.go` file located in
the package directory for the classes and are exported by that package.

![Go Module](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/GoModule.jpg)

A Go module consists of a set of packages each with its own directory.  We add a
`Module.go` file to the root directory which "promotes" the package-level
exports to the module-level.

### Coding Conventions
The `Module.go` file, `Package.go` files, and each of the concrete class
implementation follow the Crater Dog Technologies™ (aka "craterdog") coding
conventions documented [here](Conventions).  The classes defined in this Go
module can be used to _parse_, _validate_ and _format_ your `Package.go` files
to ensure that they conform to the coding conventions.

### Code Generation
Many of these files can be automatically generated during the development
process.  The generator classes use code templates that are compliant with the
coding conventions and significantly speed up the development process.  For a
detailed look at the code generation capabilities click
[here](https://github.com/craterdog/go-development-tools/wiki).

The "sidebar" in the upper right corner [↗️](Home) of your screen provides quick
access to these topics.
