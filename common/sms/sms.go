package sms

import "context"

type Message struct {
	To   string
	Body string
}

type Sender interface {
	Send(context.Context, Message) error
}
