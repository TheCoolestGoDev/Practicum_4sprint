package daysteps

import (
	"fmt"
	"time"
	"strings"
	"errors"
	"strconv"
	"log"
	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	StepsAndTime:=strings.Split(data,",")
	if len(StepsAndTime)!=2{
		return 0,0,fmt.Errorf("%w",errors.New("Lenght doesnt match"))
	}
	Steps,err:=strconv.Atoi(StepsAndTime[0])
	if Steps<=0{
		return 0,0,fmt.Errorf("%w",errors.New("Steps should be greater then zero"))
	}
	if err != nil{
		return 0,0,fmt.Errorf("%w",err)
	}
	Time,err:=time.ParseDuration(StepsAndTime[1])
	if err != nil{
		log.Println(err)
		return 0,0,err
	}
	if Time<=0{
		switch{
		case Time==0:
			log.Println(errors.New("неверная продолжительность - ноль"))
			return 0,0,errors.New("неверная продолжительность - ноль")
		case Time.Hours()<0:
			log.Println(errors.New("неверная продолжительность - отрицательное значение"))
			return 0,0,errors.New("неверная продолжительность - отрицательное значение")
		case Time.Minutes()<0:
			log.Println(errors.New("неверная продолжительность - отрицательные минуты"))
			return 0,0,errors.New(("неверная продолжительность - отрицательные минуты"))
		
	}
	}	
	return Steps,Time,nil
}

func DayActionInfo(data string, weight, height float64) string {
	Steps, Time, err := parsePackage(data)
	if err !=nil{
		log.Println(errors.New("некорректный формат"))
		return ""
	}
	if Time <=0{
		log.Println(errors.New("отрицательная или нулевая продолжительность"))
		return ""
	}
	if Steps<=0{
		log.Println(errors.New("ноль шагов"))
		return ""
	}
	Distance := float64(Steps)*stepLength
	DistanceInKm := Distance/mInKm
	calories,err:=spentcalories.WalkingSpentCalories(Steps,weight,height,Time)
	if err != nil{
		log.Println(errors.New("ошибка рассчета калорий"))
		return ""
	}
	str:=fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",Steps,DistanceInKm,calories)
	return str
}
