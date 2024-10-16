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

