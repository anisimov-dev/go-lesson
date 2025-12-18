package documentstore

import (
	"encoding/json"
	"errors"
	"fmt"
)

type DocumentFieldType string

const (
	DocumentFieldTypeString DocumentFieldType = "string"
	DocumentFieldTypeNumber DocumentFieldType = "number"
	DocumentFieldTypeBool   DocumentFieldType = "bool"
	DocumentFieldTypeArray  DocumentFieldType = "array"
	DocumentFieldTypeObject DocumentFieldType = "object"
)

type DocumentField struct {
	Type  DocumentFieldType
	Value interface{}
}

type Document struct {
	Fields map[string]DocumentField
}

var documents = map[string]*Document{}

var (
	ErrDocumentNotFound        = errors.New("document not found")
	ErrCollectionAlreadeExists = errors.New("clooection already exists")
	ErrCollectionNotFound      = errors.New("collection not found")
	ErrUsupportDocumentField   = errors.New("unsupport document field")
)

func Put(doc *Document) {
	field, ok := doc.Fields["key"]
	if !ok || field.Type != DocumentFieldTypeString {
		return
	}

	key, ok := field.Value.(string)

	if !ok {
		return
	}

	documents[key] = doc
}

func Get(key string) (*Document, bool) {
	doc, ok := documents[key]

	if !ok {
		return nil, false
	}

	return doc, true
}

func Delete(key string) bool {
	if _, ok := documents[key]; ok {
		delete(documents, key)
		return true
	}
	return false
}

func List() []*Document {
	result := make([]*Document, 0, len(documents))

	for _, doc := range documents {
		result = append(result, doc)
	}

	return result
}

func MarshalDocument(input any) (*Document, error) {
	data, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("marshal input: %w", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("unmarshal to map: %w", err)
	}

	fields := make(map[string]DocumentField)
	for k, v := range raw {
		fieldType, err := detectType(v)

		if err != nil {
			return nil, fmt.Errorf("field %s %w", k, ErrUsupportDocumentField)
		}
		fields[k] = DocumentField{Type: fieldType, Value: v}
	}
	return &Document{Fields: fields}, nil
}

func UnmarshalDocument(doc *Document, output any) error {
	raw := make(map[string]interface{})
	for k, v := range doc.Fields {
		raw[k] = v.Value
	}

	data, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("marshal doc to json: %w", err)
	}

	if err := json.Unmarshal(data, output); err != nil {
		return fmt.Errorf("unmarshal doc to json: %w", err)
	}

	return nil
}

func detectType(value interface{}) (DocumentFieldType, error) {
	switch value.(type) {
	case string:
		return DocumentFieldTypeString, nil
	case float64, int, int64:
		return DocumentFieldTypeNumber, nil
	case bool:
		return DocumentFieldTypeBool, nil
	case []interface{}:
		return DocumentFieldTypeArray, nil
	case map[string]interface{}:
		return DocumentFieldTypeObject, nil
	default:
		return "", ErrUsupportDocumentField
	}
}
