package playersgenerator

import (
	"fmt"
	"math/rand"
	"time"

	"hockey/Event_Processor/models"
)

var firstNames = []string{
 // Русские
 "Алексей", "Иван", "Сергей", "Михаил", "Андрей", "Дмитрий", "Егор", "Павел", "Олег", "Максим",
 "Антон", "Руслан", "Владимир", "Николай", "Игорь", "Кирилл", "Фёдор", "Вадим", "Георгий", "Лев",
 // Английские
 "John", "Michael", "Robert", "James", "David", "William", "Richard", "Thomas", "Charles", "Joseph",
 "Daniel", "Matthew", "Anthony", "Mark", "Andrew", "Steven", "Paul", "Kevin", "Brian", "George",
 // Испанские
 "Carlos", "José", "Luis", "Juan", "Miguel", "Francisco", "Antonio", "Diego", "Javier", "Manuel",
 "Rafael", "Fernando", "Alejandro", "Pedro", "Ricardo", "Santiago", "Andrés", "Hugo", "Emilio", "Victor",
}

var lastNames = []string{
 // Русские
 "Иванов", "Петров", "Сидоров", "Кузнецов", "Смирнов", "Попов", "Лебедев", "Новиков", "Морозов", "Егоров",
 "Соловьёв", "Васильев", "Зайцев", "Фролов", "Виноградов", "Козлов", "Макаров", "Никитин", "Орлов", "Сорокин",
 // Английские
 "Smith", "Johnson", "Brown", "Taylor", "Anderson", "Thomas", "Jackson", "White", "Harris", "Martin",
 "Thompson", "Garcia", "Martinez", "Robinson", "Clark", "Rodriguez", "Lewis", "Lee", "Walker", "Hall",
 // Испанские
 "González", "Rodríguez", "López", "Hernández", "Pérez", "Sánchez", "Ramírez", "Torres", "Flores", "Rivera",
 "Gómez", "Díaz", "Álvarez", "Moreno", "Castro", "Ortiz", "Rubio", "Vargas", "Jiménez", "Molina",
}

func randomName() string {
 return fmt.Sprintf("%s %s", firstNames[rand.Intn(len(firstNames))], lastNames[rand.Intn(len(lastNames))])
}

func GenerateTeam(teamName string) []models.Player {
 rand.Seed(time.Now().UnixNano())

 positions := map[string]int{
  "Нападающий":  12,
  "Защитник":    8,
  "Вратарь":     1,
 }

 var players []models.Player
 idCounter := 1

 for pos, count := range positions {
  for i := 0; i < count; i++ {
   player := models.Player{
    PlayerID:       idCounter,
    PlayerName:     randomName(),
    PlayerNumber:   fmt.Sprintf("%d", rand.Intn(99)+1),
    PlayerPosition: pos,
    Team:           teamName,
   }
   players = append(players, player)
   idCounter++
  }
 }
 return players
}