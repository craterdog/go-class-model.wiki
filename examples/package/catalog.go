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

/*
┌────────────────────────────────── WARNING ───────────────────────────────────┐
│                 This class file was automatically generated.                 │
│   Updates to any section other than the Private Methods may be overwritten.  │
└──────────────────────────────────────────────────────────────────────────────┘
*/

package example

import (
	fmt "fmt"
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
	var associations = []AssociationLike[K, V]{}
	var catalog = &catalog_[K, V]{
		keys,
		associations,
	}
	return catalog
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

// Constant Methods

func (c *catalogClass_[K, V]) DefaultRanker() RankingFunction[AssociationLike[K, V]] {
	return c.defaultRanker_
}

// Function Methods

func (c *catalogClass_[K, V]) Extract(
	catalog CatalogLike[K, V],
	keys Sequential[K],
) CatalogLike[K, V] {
	var result_ CatalogLike[K, V]
	// TBD - Add the function implementation.
	return result_
}

func (c *catalogClass_[K, V]) Merge(
	first CatalogLike[K, V],
	second CatalogLike[K, V],
) CatalogLike[K, V] {
	var result_ CatalogLike[K, V]
	// TBD - Add the function implementation.
	return result_
}

// INSTANCE INTERFACE

// Principal Methods

func (v *catalog_[K, V]) GetClass() CatalogClassLike[K, V] {
	return catalogReference[K, V]()
}

func (v *catalog_[K, V]) SortValues() {
	// TBD - Add the method implementation.
}

func (v *catalog_[K, V]) SortValuesWithRanker(
	ranker RankingFunction[AssociationLike[K, V]],
) {
	// TBD - Add the method implementation.
}

// Attribute Methods

// Associative[K, V] Methods

func (v *catalog_[K, V]) GetKeys() Sequential[K] {
	var size = v.associations_.GetSize()
	var keys = Array[K]().MakeWithSize(size)
	var array = v.associations_.AsArray()
	for index, association := range array {
		var key = association.GetKey()
		keys.SetValue(index, key)
	}
	return keys
}

func (v *catalog_[K, V]) GetValue(
	key K,
) V {
	var value V // Set the return value to its zero value.
	var association, exists = v.keys_[key]
	if exists {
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
		var Association = Association[K, V]()
		association = Association.Make(key, value)
		v.keys_[key] = association
		v.associations_ = append(v.associations_, association)
	}
}

// Sequential[AssociationLike[K, V]] Methods

func (v *catalog_[K, V]) IsEmpty() bool {
	return len(v.associations_) == 0
}

func (v *catalog_[K, V]) GetSize() uint {
	return uint(len(v.associations_))
}

func (v *catalog_[K, V]) AsArray() []AssociationLike[K, V] {
	var length = len(v.associations_)
	var array = make([]AssociationLike[K, V], length)
	copy(array, v.associations_) // Make a copy of the private attribute.
	return array
}

// PROTECTED INTERFACE

// Private Methods

// Instance Structure

type catalog_[K comparable, V any] struct {
	// Declare the instance attributes.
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
			// defaultRanker_: constantValue,
		}
		catalogMap_[name] = class
	}
	catalogMutex_.Unlock()

	// Return a reference to the bound class type.
	return class
}
