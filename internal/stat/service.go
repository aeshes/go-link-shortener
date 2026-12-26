package stat

import (
	"go/adv-demo/pkg/event"
	"log"
)

type StatServiceDependencies struct {
	EventBus       *event.EventBus
	StatRepository *StatRepository
}

type StatService struct {
	EventBus       *event.EventBus
	StatRepository *StatRepository
}

func NewStatService(dependencies *StatServiceDependencies) *StatService {
	return &StatService{
		EventBus:       dependencies.EventBus,
		StatRepository: dependencies.StatRepository,
	}
}

func (s *StatService) AddClick() {
	for msg := range s.EventBus.Subscribe() {
		if msg.Type == event.LinkVisitedEvent {
			id, ok := msg.Data.(uint)
			if !ok {
				log.Fatalln("Bad EventLinkVisited data:", msg.Data)
				continue
			}
			s.StatRepository.AddClick(id)
			log.Println("Add click:", id)
		}
	}
}
