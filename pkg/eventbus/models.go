package eventbus

type Event struct {
	Topic   string
	Payload any
}

func NewEvent(topic string, payload any) Event {
	return Event{
		Topic:   topic,
		Payload: payload,
	}
}
