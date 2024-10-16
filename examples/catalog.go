package main

import (
	fmt "fmt"
	syn "sync"
)

/********************************* Package.go *********************************/

// Types

/*
Rank is a constrained type representing the possible relative rankings for two
values.
*/
type Rank uint8

const (
	LesserRank Rank = iota
	EqualRank
	GreaterRank
)

// Functionals

/*
RankingFunction[V any] is a functional type that defines the signature for any
function that can determine the relative ranking of two values.
*/
type RankingFunction[V any] func(
	first V,
	second V,
) Rank

// Aspects

/*
Associative[K comparable, V any] defines the set of method signatures that
must be supported by all sequences of key-value associations.
*/
type Associative[K comparable, V any] interface {
	// Methods
	GetValue(key K) V
	SetValue(
		key K,
		value V,
	)
	AddAssociation(association AssociationLike[K, V])
}

/*
Sequential[V any] is an aspect interface that defines a set of method signatures
that must be supported by each instance of a sequential concrete class.
*/
type Sequential[V any] interface {
	// Methods
	IsEmpty() bool
	GetSize() int
	AsArray() []V
}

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

/*
CatalogClassLike[K comparable, V any] is a class interface that defines the
set of class constants, constructors and functions that must be supported by
each catalog-like concrete class.
*/
type CatalogClassLike[K comparable, V any] interface {
	// Constants
	Association() AssociationClassLike[K, V]

	// Constructors
	Make() CatalogLike[K, V]
	MakeFromArray(associations []AssociationLike[K, V]) CatalogLike[K, V]
	MakeFromMap(associations map[K]V) CatalogLike[K, V]
	MakeFromSequence(associations Sequential[AssociationLike[K, V]]) CatalogLike[K, V]
}

// Instances

/*
AssociationLike[K comparable, V any] is an instance interface that defines
the complete set of instance attributes, abstractions and methods that must be
supported by each instance of a concrete association-like class.
*/
type AssociationLike[K comparable, V any] interface {
	// Attributes
	GetClass() AssociationClassLike[K, V]
	GetKey() K
	GetValue() V
	SetValue(value V)
}

/*
CatalogLike[K comparable, V any] is an instance interface that defines the
complete set of instance attributes, abstractions and methods that must be
supported by each instance of a concrete catalog-like class.
*/
type CatalogLike[K comparable, V any] interface {
	// Attributes
	GetClass() CatalogClassLike[K, V]

	// Abstractions
	Associative[K, V]
	Sequential[AssociationLike[K, V]]

	// Public
	SortValues(ranker RankingFunction[AssociationLike[K, V]])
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

/********************************* catalog.go *********************************/

// CLASS ACCESS

// Reference

var catalogClass = map[string]any{}
var catalogMutex syn.Mutex

// Function

func Catalog[K comparable, V any]() CatalogClassLike[K, V] {
	// Generate the name of the bound class type.
	var class CatalogClassLike[K, V]
	var name = fmt.Sprintf("%T", class)

	// Check for existing bound class type.
	catalogMutex.Lock()
	var value = catalogClass[name]
	switch actual := value.(type) {
	case *catalogClass_[K, V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &catalogClass_[K, V]{
			associationClass_: Association[K, V](),
		}
		catalogClass[name] = class
	}
	catalogMutex.Unlock()

	// Return a reference to the bound class type.
	return class
}

// CLASS METHODS

// Target

type catalogClass_[K comparable, V any] struct {
	associationClass_ AssociationClassLike[K, V]
}

// Constants

func (c *catalogClass_[K, V]) Association() AssociationClassLike[K, V] {
	return c.associationClass_
}

// Constructors

func (c *catalogClass_[K, V]) Make() CatalogLike[K, V] {
	var keys = map[K]AssociationLike[K, V]{}
	var associations = []AssociationLike[K, V]{}
	return &catalog_[K, V]{
		c,
		keys,
		associations,
	}
}

func (c *catalogClass_[K, V]) MakeFromArray(
	associations []AssociationLike[K, V],
) CatalogLike[K, V] {
	var catalog = c.Make()
	for _, association := range associations {
		catalog.AddAssociation(association)
	}
	return catalog
}

func (c *catalogClass_[K, V]) MakeFromMap(
	associations map[K]V,
) CatalogLike[K, V] {
	var catalog = c.Make()
	for key, value := range associations {
		catalog.SetValue(key, value)
	}
	return catalog
}

func (c *catalogClass_[K, V]) MakeFromSequence(
	associations Sequential[AssociationLike[K, V]],
) CatalogLike[K, V] {
	var array = associations.AsArray()
	var catalog = c.MakeFromArray(array)
	return catalog
}

// INSTANCE METHODS

// Target

type catalog_[K comparable, V any] struct {
	class_        CatalogClassLike[K, V]
	keys_         map[K]AssociationLike[K, V]
	associations_ []AssociationLike[K, V]
}

// Attributes

func (v *catalog_[K, V]) GetClass() CatalogClassLike[K, V] {
	return v.class_
}

// Associative

func (v *catalog_[K, V]) GetValue(key K) V {
	var value V // Set the return value to its zero value.
	var association, exists = v.keys_[key]
	if exists {
		// Extract the value.
		value = association.GetValue()
	}
	return value
}

func (v *catalog_[K, V]) SetValue(key K, value V) {
	var association, exists = v.keys_[key]
	if exists {
		// Update the value of the existing association in the catalog.
		association.SetValue(value)
	} else {
		// Add the new association to the catalog.
		var Association = Association[K, V]()
		association = Association.MakeWithAttributes(key, value)
		v.keys_[key] = association
		v.associations_ = append(v.associations_, association)
	}
}

func (v *catalog_[K, V]) AddAssociation(association AssociationLike[K, V]) {
	var key = association.GetKey()
	var value = association.GetValue()
	v.SetValue(key, value)
}

// Sequential

func (v *catalog_[K, V]) IsEmpty() bool {
	return len(v.associations_) == 0
}

func (v *catalog_[K, V]) GetSize() int {
	return len(v.associations_)
}

func (v *catalog_[K, V]) AsArray() []AssociationLike[K, V] {
	var length = len(v.associations_)
	var result = make([]AssociationLike[K, V], length)
	copy(result, v.associations_) // Return a copy of the private attribute.
	return result
}

// Public

func (v *catalog_[K, V]) SortValues(ranker RankingFunction[AssociationLike[K, V]]) {
	// TBA - Add the implementation.
}

/******************************************************************************/

// USAGE EXAMPLE

func main() {
	// Retrieve a specific catalog class.
	var Catalog = Catalog[string, float64]()

	// Retrieve the corresponding association class.
	var Association = Catalog.Association()

	// Create a new empty catalog class instance.
	var catalog = Catalog.Make()

	// Add a new association to the catalog.
	var association = Association.MakeWithAttributes("answer", 42.0)
	catalog.AddAssociation(association)

	// Set a new value associated with a key to the catalog.
	catalog.SetValue("pi", 3.1415)
	fmt.Printf("empty: %v\n", catalog.IsEmpty())
	fmt.Printf("size: %v\n", catalog.GetSize())
	fmt.Printf("answer: %v\n", catalog.GetValue("answer"))
	fmt.Printf("pi: %v\n", catalog.GetValue("pi"))
}
