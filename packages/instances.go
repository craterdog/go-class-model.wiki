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

