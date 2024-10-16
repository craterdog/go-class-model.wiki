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

