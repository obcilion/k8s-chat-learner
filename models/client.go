package models

type CreateClientInput struct {
	Name	string	`json:"name"`
}

type Client struct {
	Name	string	`json:"name"`
	Id 		string	`json:"id"`
	Secret 	string	`json:"secret"`
}

type ClientOutput struct {
	Name	string	`json:"name"`
	Id		string	`json:"id"`
}