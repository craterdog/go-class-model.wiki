/*
................................................................................
.                   Copyright (c) 2024.  All Rights Reserved.                  .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

/*
Package <packageName> provides...

For detailed documentation on this package refer to the wiki:
  - https://github.com/<repository-name>/wiki

This package follows the Crater Dog Technologies™ Go Coding Conventions located
here:
  - https://github.com/craterdog/go-class-model/wiki

Additional implementations of the concrete classes provided by this package can
be developed and used seamlessly since the interface definitions only depend on
other interfaces and primitive types—and the class implementations only depend
on interfaces, not on each other.
*/
package <packageName>

// Types

/*
<ConstrainedType> is a constrained type representing...
*/
type <ConstrainedType> uint8

const (
	<1stValue> <ConstrainedType> = iota
	<2ndValue>
	<3rdValue>
	...
)
...

// Functionals

/*
<FunctionName>Function is a functional type that defines the signature for any
function that...
*/
type <FunctionName>Function func(<argumentTypes>) <AbstractType>
...

// Aspects

/*
<AspectName> is an aspect interface that defines a set of method signatures
that must be supported by each instance of a concrete <aspect name> class.
*/
type <AspectName> interface {
	// Methods
	<MethodName>(<argumentTypes>) <AbstractType>
	...
}
...

// Classes

/*
<ClassName>ClassLike is a class interface that defines the complete set of class
constants, constructors and functions that must be supported by each concrete
<class-name>-like class.
*/
type <ClassName>ClassLike interface {
	// Constants
	<ConstantName>() <AbstractType>
	...

	// Constructors
	Make() <ClassName>Like
	MakeFrom<Context>(<argumentTypes>) <ClassName>Like
	MakeWith<Attributes>(<argumentTypes>) <ClassName>Like
	...

	// Functions
	<FunctionName>(<argumentTypes>) <AbstractType>
	...
}
...

// Instances

/*
<ClassName>Like is an instance interface that defines the complete set of
instance attribute, abstractions and methods that must be supported by each
instance of a concrete <class-name>-like class.
*/
type <ClassName>Like interface {
	// Attributes
	Is<AttributeName>() bool
	Get<AttributeName>() <AttributeType>
	Set<AttributeName>(<attributeName> <AttributeType>)
	...

	// Abstractions
	<AspectName>
	...

	// Methods
	<MethodName>(<argumentTypes>) <AbstractType>
	...
}
...

