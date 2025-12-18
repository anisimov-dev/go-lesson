package users

import (
	"encoding/json"
	"errors"
	"fmt"
	"go-lesson/documentstore"
)

var (
	ErrorUserNotFound = errors.New("user not found")
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Service struct {
	coll map[string]*documentstore.Document
}

func NewService() *Service {
	return &Service{
		coll: map[string]*documentstore.Document{},
	}
}

func (s *Service) CreateUser(u *User) (*User, error) {
	doc, err := documentstore.MarshalDocument(u)
	if err != nil {
		return nil, err
	}

	doc.Fields["key"] = documentstore.DocumentField{
		Type:  documentstore.DocumentFieldTypeString,
		Value: u.ID,
	}

	s.coll[u.ID] = doc
	documentstore.Put(doc)

	return u, nil
}

func (s *Service) ListUsers() ([]User, error) {
	docs := documentstore.List()
	users := make([]User, 0, len(docs))

	for _, d := range docs {
		var u User
		if err := documentstore.UnmarshalDocument(d, &u); err == nil {
			users = append(users, u)
		}
	}
	return users, nil
}

func (s *Service) GetUser(userID string) (*User, error) {
	doc, ok := s.coll[userID]

	if !ok {
		return nil, ErrorUserNotFound
	}

	var u User
	if err := documentstore.UnmarshalDocument(doc, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Service) DeleteUser(userID string) error {
	if _, ok := s.coll[userID]; !ok {
		return ErrorUserNotFound
	}

	delete(s.coll, userID)
	if !documentstore.Delete(userID) {
		return documentstore.ErrDocumentNotFound
	}
	return nil
}

func (s *Service) DumpJSON() {
	users, _ := s.ListUsers()
	data, _ := json.MarshalIndent(users, "", " ")
	fmt.Println(string(data))
}
