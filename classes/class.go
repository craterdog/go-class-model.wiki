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

package <packageName>

import (
	fmt "fmt"
	...
)

// CLASS ACCESS

// Reference

var <className>Class = &<className>Class_{
	// Initialize the class constants.
	<constantName>_: <constantValue>,
	...
}

// Function

func <ClassName>() <ClassName>ClassLike {
	return <className>Class
}

// CLASS METHODS

// Target

type <className>Class_ struct {
	// Define the class constants.
	<constantName>_ <AbstractType>
	...
}

// Constants

func (c *<className>Class_) <ConstantName>() <AbstractType> {
	return c.<constantName>_
}
...

// Constructors

func (c *<className>Class_) Make() <ClassName>Like {
	// Return a new instance of the class.
	var instance = &<className>_{
		// Initialize the instance attributes.
		class_: c,
		<attributeName>_: <attributeValue>,
		...
	}
	return instance
}

func (c *<className>Class_) MakeFromValue(value <primitiveType>) <ClassName>Like {
	// Validate the passed in primitive value.
	...

	// Return the value as the constrained type.
	return <className>_(value)
}

func (c *<className>Class_) MakeFrom<Context>(<argumentTypes>) <ClassName>Like {
	// Calculate the attribute values based on the context.
	...

	// Return a new instance of the class.
	var instance = &<className>_{
		// Initialize the instance attributes.
		class_: c,
		<attributeName>_: <attributeValue>,
		...
	}
	return instance
}

func (c *<className>Class_) MakeWith<Attributes>(<argumentTypes>) <ClassName>Like {
	// Validate the passed attribute arguments.
	...

	// Return a new instance of the class.
	var instance = &<className>_{
		// Initialize the instance attributes.
		class_: c,
		<attributeName>_: <attributeValue>,
		...
	}
	return instance
}

...

// Functions

func (c *<className>Class_) <FunctionName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

// INSTANCE METHODS

// Target

type <className>_ struct {
	// Define the instance attributes.
	class_ <ClassName>ClassLike
	<attributeName>_ <AbstractType>
	...
}

// Attributes

func (v *<className>_) GetClass() <ClassName>ClassLike {
	return v.class_
}

func (v *<className>_) Is<AttributeName>() bool {
	return v.<attributeName>_
}

func (v *<className>_) Get<AttributeName>() <AttributeType> {
	return v.<attributeName>_
}

func (v *<className>_) Set<AttributeName>(<attributeName> <AttributeType>) {
	// Validate the new attribute value.
	...
	v.<attributeName>_ = <attributeName>
}
...

// <AspectName>

func (v *<className>_) <MethodName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

// Public

func (v *<className>_) <MethodName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

// Private

func (v *<className>_) <methodName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

