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

