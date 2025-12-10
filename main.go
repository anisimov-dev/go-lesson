package main

import (
	"fmt"
	"go-lesson/documentstore"
)

func main() {
	doc1 := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key":   {Type: documentstore.DocumentFieldTypeString, Value: "user1"},
			"name":  {Type: documentstore.DocumentFieldTypeString, Value: "cat1"},
			"age":   {Type: documentstore.DocumentFieldTypeNumber, Value: 22},
			"admin": {Type: documentstore.DocumentFieldTypeBool, Value: true},
		},
	}

	documentstore.Put(doc1)

	doc2 := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key":   {Type: documentstore.DocumentFieldTypeString, Value: "user2"},
			"name":  {Type: documentstore.DocumentFieldTypeString, Value: "cat2"},
			"age":   {Type: documentstore.DocumentFieldTypeNumber, Value: 33},
			"admin": {Type: documentstore.DocumentFieldTypeBool, Value: false},
		},
	}
	documentstore.Put(doc2)

	if d, ok := documentstore.Get("user1"); ok {
		fmt.Println("Found document:", d.Fields["key"].Value)
	}

	if documentstore.Delete("user1") {
		fmt.Println("user1 deleted")
	}

	fmt.Println("List:")
	for _, d := range documentstore.List() {
		fmt.Println("-", d.Fields["key"].Value)
	}
}
