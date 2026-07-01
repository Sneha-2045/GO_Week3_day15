package main

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = []User{
	{ID: 1, Name: "Sneha", Email: "sneha@gmail.com"},
	{ID: 2, Name: "Rahul", Email: "rahul@gmail.com"},
}