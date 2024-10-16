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

