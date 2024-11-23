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

func Catalog[K comparable, V any]() CatalogClassLike[K, V] {
	return catalogReference[K, V]()
}

// Constructor Methods

func (c *catalogClass_[K, V]) Make() CatalogLike[K, V] {
	var keys = map[K]AssociationLike[K, V]{}
	var associations = Array[AssociationLike[K, V]]().MakeWithSize(16)
	var instance = &catalog_[K, V]{
		keys_:         keys,
		associations_: associations,
	}
	return instance
}

func (c *catalogClass_[K, V]) MakeFromArray(
	associations []AssociationLike[K, V],
) CatalogLike[K, V] {
	var instance = c.Make()
	for _, association := range associations {
		var key = association.GetKey()
		var value = association.GetValue()
		instance.SetValue(key, value)
	}
	return instance
}

func (c *catalogClass_[K, V]) MakeFromMap(
	associations map[K]V,
) CatalogLike[K, V] {
	var instance = c.Make()
	for key, value := range associations {
		instance.SetValue(key, value)
	}
	return instance
}

func (c *catalogClass_[K, V]) MakeFromSequence(
	associations Sequential[AssociationLike[K, V]],
) CatalogLike[K, V] {
	var array = associations.AsArray()
	var instance = c.MakeFromArray(array)
	return instance
}

// Constant Methods

func (c *catalogClass_[K, V]) DefaultRanker() RankingFunction[AssociationLike[K, V]] {
	return c.defaultRanker_
}

// Function Methods

func (c *catalogClass_[K, V]) Extract(
	catalog CatalogLike[K, V],
	keys Sequential[K],
) CatalogLike[K, V] {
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

func (c *catalogClass_[K, V]) Merge(
	first CatalogLike[K, V],
	second CatalogLike[K, V],
) CatalogLike[K, V] {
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

func (v *catalog_[K, V]) GetClass() CatalogClassLike[K, V] {
	return catalogReference[K, V]()
}

func (v *catalog_[K, V]) SortValues() {
	v.associations_.SortValues()
}

func (v *catalog_[K, V]) SortValuesWithRanker(
	ranker RankingFunction[AssociationLike[K, V]],
) {
	v.associations_.SortValuesWithRanker(ranker)
}

// Attribute Methods

// Associative[K, V] Methods

func (v *catalog_[K, V]) GetKeys() Sequential[K] {
	var size = v.associations_.GetSize()
	var keys = Array[K]().MakeWithSize(size)
	var array = v.associations_.AsArray()
	for index, association := range array {
		var key = association.GetKey()
		keys.SetValue(Size(uint(index)), key)
	}
	return keys
}

func (v *catalog_[K, V]) GetValue(
	key K,
) V {
	var value V // Set the return value to its zero value.
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Extract the value.
		value = association.GetValue()
	}
	return value
}

func (v *catalog_[K, V]) SetValue(
	key K,
	value V,
) {
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Update the value of the existing association in the catalog.
		association.SetValue(value)
	} else {
		// Add the new association to the catalog.
		var index = len(v.keys_)
		var association = Association[K, V]().Make(key, value)
		v.keys_[key] = association
		v.associations_.SetValue(Size(uint(index)), association)
	}
}

// Sequential[AssociationLike[K, V]] Methods

func (v *catalog_[K, V]) IsEmpty() bool {
	return v.associations_.GetSize() == 0
}

func (v *catalog_[K, V]) GetSize() Size {
	return v.associations_.GetSize()
}

func (v *catalog_[K, V]) AsArray() []AssociationLike[K, V] {
	var size = v.associations_.GetSize()
	var length = int(size)
	var array = make([]AssociationLike[K, V], length)
	copy(array, v.associations_.AsArray())
	return array
}

// PROTECTED INTERFACE

// Private Methods

// Instance Structure

type catalog_[K comparable, V any] struct {
	// Declare the instance attributes.
	keys_         map[K]AssociationLike[K, V]
	associations_ ArrayLike[AssociationLike[K, V]]
}

// Class Structure

type catalogClass_[K comparable, V any] struct {
	// Declare the class constants.
	defaultRanker_ RankingFunction[AssociationLike[K, V]]
}

// Class Reference

var catalogMap_ = map[string]any{}
var catalogMutex_ syn.Mutex

func catalogReference[K comparable, V any]() *catalogClass_[K, V] {
	// Generate the name of the bound class type.
	var class *catalogClass_[K, V]
	var name = fmt.Sprintf("%T", class)

	// Check for an existing bound class type.
	catalogMutex_.Lock()
	var value = catalogMap_[name]
	switch actual := value.(type) {
	case *catalogClass_[K, V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &catalogClass_[K, V]{
			// Initialize the class constants.
			defaultRanker_: nil,
		}
		catalogMap_[name] = class
	}
	catalogMutex_.Unlock()

	// Return a reference to the bound class type.
	return class
}
