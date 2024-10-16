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

