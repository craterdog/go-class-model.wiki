/*
................................................................................
.                  Copyright (c) 2024.  All Rights Reserved.                   .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

package example

import (
	fmt "fmt"
	uti "github.com/craterdog/go-missing-utilities/v2"
	syn "sync"
)

// CLASS INTERFACE

// Access Function

func CatalogClass[V any]() CatalogClassLike[V] {
	return catalogClassReference[V]()
}

// Constructor Methods

func (c *catalogClass_[V]) Make() CatalogLike[V] {
	var Array = ArrayClass[AssociationLike[Identifier, V]]()
	var keys = map[Identifier]AssociationLike[Identifier, V]{}
	var associations = Array.MakeWithSize(16)
	var instance = &catalog_[V]{
		keys_:         keys,
		associations_: associations,
	}
	return instance
}

func (c *catalogClass_[V]) MakeFromArray(
	associations []AssociationLike[Identifier, V],
) CatalogLike[V] {
	var instance = c.Make()
	for _, association := range associations {
		var key = association.GetKey()
		var value = association.GetValue()
		instance.SetValue(key, value)
	}
	return instance
}

func (c *catalogClass_[V]) MakeFromMap(
	associations map[Identifier]V,
) CatalogLike[V] {
	var instance = c.Make()
	for key, value := range associations {
		instance.SetValue(key, value)
	}
	return instance
}

func (c *catalogClass_[V]) MakeFromSequence(
	associations Sequential[AssociationLike[Identifier, V]],
) CatalogLike[V] {
	var array = associations.AsArray()
	var instance = c.MakeFromArray(array)
	return instance
}

// Constant Methods

func (c *catalogClass_[V]) Ranker() RankingFunction[AssociationLike[Identifier, V]] {
	return c.ranker_
}

// Function Methods

func (c *catalogClass_[V]) Extract(
	catalog CatalogLike[V],
	keys Sequential[Identifier],
) CatalogLike[V] {
	var extracted = c.Make()
	var array = keys.AsArray()
	for _, key := range array {
		var value = catalog.GetValue(key)
		if uti.IsDefined(value) {
			extracted.SetValue(key, value)
		}
	}
	return extracted
}

func (c *catalogClass_[V]) Merge(
	first CatalogLike[V],
	second CatalogLike[V],
) CatalogLike[V] {
	var merged = c.MakeFromSequence(first)
	var array = second.AsArray()
	for _, association := range array {
		var key = association.GetKey()
		var value = association.GetValue()
		merged.SetValue(key, value)
	}
	return merged
}

// INSTANCE INTERFACE

// Principal Methods

func (v *catalog_[V]) GetClass() CatalogClassLike[V] {
	return catalogClassReference[V]()
}

func (v *catalog_[V]) SortValues() {
	var Catalog = catalogClassReference[V]()
	var ranker = Catalog.ranker_
	v.associations_.SortValuesWithRanker(ranker)
}

// Attribute Methods

// Associative[Identifier, V] Methods

func (v *catalog_[V]) GetKeys() Sequential[Identifier] {
	var Array = ArrayClass[Identifier]()
	var size = v.associations_.GetSize()
	var keys = Array.MakeWithSize(size)
	var array = v.associations_.AsArray()
	for index, association := range array {
		var key = association.GetKey()
		keys.SetValue(Ordinal(uint64(index)), key)
	}
	return keys
}

func (v *catalog_[V]) GetValue(
	key Identifier,
) V {
	var value V // Set the return value to its zero value.
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Extract the value.
		value = association.GetValue()
	}
	return value
}

func (v *catalog_[V]) SetValue(
	key Identifier,
	value V,
) {
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Update the value of the existing association in the catalog.
		association.SetValue(value)
	} else {
		// Add the new association to the catalog.
		var Association = AssociationClass[Identifier, V]()
		var index = len(v.keys_)
		var association = Association.Make(key, value)
		v.keys_[key] = association
		v.associations_.SetValue(Ordinal(uint64(index)), association)
	}
}

// Sequential[AssociationLike[Identifier, V]] Methods

func (v *catalog_[V]) IsEmpty() bool {
	return v.associations_.GetSize() == 0
}

func (v *catalog_[V]) GetSize() Ordinal {
	return v.associations_.GetSize()
}

func (v *catalog_[V]) AsArray() []AssociationLike[Identifier, V] {
	var size = v.associations_.GetSize()
	var length = int(size)
	var array = make([]AssociationLike[Identifier, V], length)
	copy(array, v.associations_.AsArray())
	return array
}

// PROTECTED INTERFACE

// Private Methods

// Instance Structure

type catalog_[V any] struct {
	// Declare the instance attributes.
	keys_         map[Identifier]AssociationLike[Identifier, V]
	associations_ ArrayLike[AssociationLike[Identifier, V]]
}

// Class Structure

type catalogClass_[V any] struct {
	// Declare the class constants.
	ranker_ RankingFunction[AssociationLike[Identifier, V]]
}

// Class Reference

var catalogMap_ = map[string]any{}
var catalogMutex_ syn.Mutex

func catalogClassReference[V any]() *catalogClass_[V] {
	// Generate the name of the bound class type.
	var class *catalogClass_[V]
	var name = fmt.Sprintf("%T", class)

	// Check for an existing bound class type.
	catalogMutex_.Lock()
	var value = catalogMap_[name]
	switch actual := value.(type) {
	case *catalogClass_[V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &catalogClass_[V]{
			// Initialize the class constants.
			ranker_: func(
				first AssociationLike[Identifier, V],
				second AssociationLike[Identifier, V],
			) Rank {
				var firstIdentifier = first.GetKey()
				var secondIdentifier = second.GetKey()
				switch {
				case firstIdentifier < secondIdentifier:
					return LesserRank
				case firstIdentifier > secondIdentifier:
					return GreaterRank
				default:
					return EqualRank
				}
			},
		}
		catalogMap_[name] = class
	}
	catalogMutex_.Unlock()

	// Return a reference to the bound class type.
	return class
}
