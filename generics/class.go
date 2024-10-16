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
	syn "sync"
	...
)

// CLASS ACCESS

// Reference

var <className>Class = map[string]any{}
var <className>Mutex syn.Mutex

// Function

func <ClassName>[<parameterTypes>]() <ClassName>ClassLike[<parameters>] {
	// Generate the name of the bound class type.
	var class <ClassName>ClassLike[<parameters>]
	var name = fmt.Sprintf("%T", class)

	// Check for an existing bound class type.
	<className>Mutex.Lock()
	var value = <className>Class[name]
	switch actual := value.(type) {
	case *<className>Class_[<parameters>]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &<className>Class_[<parameters>]{
			// Initialize the class constants.
			<constantName>_: <constantValue>,
			...
		}
		<className>Class[name] = class
	}
	<className>Mutex.Unlock()

	// Return a reference to the bound class type.
	return class
}

// CLASS METHODS

// Target

type <className>Class_[<parameterTypes>] struct {
	// Define the class constants.
	<constantName>_ <AbstractType>
	...
}

// Constants

func (c *<className>Class_[<parameters>]) <ConstantName>() <AbstractType> {
	return c.<constantName>_
}
...

// Constructors

func (c *<className>Class_[<parameters>]) Make() <ClassName>Like[<parameters>] {
	// Return a new instance of the class.
	var instance = &<className>_[<parameters>]{
		// Initialize the instance attributes.
		class_: c,
		<attributeName>_: <attributeValue>,
		...
	}
	return instance
}

func (c *<className>Class_[<parameters>]) MakeFromValue(value <primitiveType>) <ClassName>Like[<parameters>] {
	// Validate the passed in primitive value.
	...

	// Return the value as the constrained type.
	return <className>_[<parameters>](value)
}

func (c *<className>Class_[<parameters>]) MakeFrom<Context>(<argumentTypes>) <ClassName>Like[<parameters>] {
	// Calculate the attribute values based on the context.
	...

	// Return a new instance of the class.
	var instance = &<className>_[<parameters>]{
		// Initialize the instance attributes.
		class_: c,
		<attributeName>_: <attributeValue>,
		...
	}
	return instance
}

func (c *<className>Class_[<parameters>]) MakeWith<Attributes>(<argumentTypes>) <ClassName>Like[<parameters>] {
	// Validate the passed attribute arguments.
	...

	// Return a new instance of the class.
	var instance = &<className>_[<parameters>]{
		// Initialize the instance attributes.
		class_: c,
		<attributeName>_: <attributeValue>,
		...
	}
	return instance
}

...

// Functions

func (c *<className>Class_[<parameters>]) <FunctionName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

// INSTANCE METHODS

// Target

type <className>_[<parameterTypes>] struct {
	// Define the instance attributes.
	class_ <ClassName>ClassLike[<parameters>]
	<attributeName>_ <AbstractType>
	...
}

// Attributes

func (v *<className>_[<parameters>]) GetClass() <ClassName>ClassLike[<parameters>] {
	return v.class_
}

func (v *<className>_[<parameters>]) Is<AttributeName>() bool {
	return v.<attributeName>_
}

func (v *<className>_[<parameters>]) Get<AttributeName>() <AttributeType> {
	return v.<attributeName>_
}

func (v *<className>_[<parameters>]) Set<AttributeName>(<attributeName> <AttributeType>) {
	// Validate the new attribute value.
	...
	v.<attributeName>_ = <attributeName>
}
...

// <AspectName>

func (v *<className>_[<parameters>]) <MethodName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

// Public

func (v *<className>_[<parameters>]) <MethodName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

// Private

func (v *<className>_[<parameters>]) <methodName>(<argumentTypes>) <AbstractType> {
	var <result> <AbstractType>
	...
	return <result>
}
...

