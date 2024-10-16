package main

import (
	fmt "fmt"
	syn "sync"
)

/********************************* Package.go *********************************/

// Classes

/*
AssociationClassLike[K comparable, V any] is a class interface that defines the
set of class constants, constructors and functions that must be supported by
each association-like concrete class.
*/
type AssociationClassLike[K comparable, V any] interface {
	// Constructors
	MakeWithAttributes(
		key K,
		value V,
	) AssociationLike[K, V]
}

// Instances

/*
AssociationLike[K comparable, V any] is an instance interface that defines
the complete set of instance attributes, abstractions and methods that must be
supported by each instance of an association-like concrete class.
*/
type AssociationLike[K comparable, V any] interface {
	// Attributes
	GetClass() AssociationClassLike[K, V]
	GetKey() K
	GetValue() V
	SetValue(value V)
}

/******************************* association.go *******************************/

// CLASS ACCESS

// Reference

var associationClass = map[string]any{}
var associationMutex syn.Mutex

// Function

func Association[K comparable, V any]() AssociationClassLike[K, V] {
	// Generate the name of the bound class type.
	var class AssociationClassLike[K, V]
	var name = fmt.Sprintf("%T", class)

	// Check for existing bound class type.
	associationMutex.Lock()
	var value = associationClass[name]
	switch actual := value.(type) {
	case *associationClass_[K, V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &associationClass_[K, V]{
			// This class has no private constants to initialize.
		}
		associationClass[name] = class
	}
	associationMutex.Unlock()

	// Return a reference to the bound class type.
	return class
}

// CLASS METHODS

// Target

type associationClass_[K comparable, V any] struct {
	// This class has no class constants.
}

// Constructors

func (c *associationClass_[K, V]) MakeWithAttributes(
	key K,
	value V,
) AssociationLike[K, V] {
	return &association_[K, V]{
		class_: c,
		key_:   key,
		value_: value,
	}
}

// INSTANCE METHODS

// Target

type association_[K comparable, V any] struct {
	class_ AssociationClassLike[K, V]
	key_   K
	value_ V
}

// Attributes

func (v *association_[K, V]) GetClass() AssociationClassLike[K, V] {
	return v.class_
}

func (v *association_[K, V]) GetKey() K {
	return v.key_
}

func (v *association_[K, V]) GetValue() V {
	return v.value_
}

func (v *association_[K, V]) SetValue(value V) {
	v.value_ = value
}

/******************************************************************************/

// USAGE EXAMPLE

func main() {
	// Retrieve a specific association class.
	var Association = Association[string, int]()

	// Create a new association.
	var key string = "answer"
	var value int = 42
	var association = Association.MakeWithAttributes(key, value)
	fmt.Printf("key: %q, value: %v\n", association.GetKey(), association.GetValue())

	// Change the value of the association.
	association.SetValue(25)
	fmt.Printf("key: %q, updated value: %v\n", association.GetKey(), association.GetValue())
}
