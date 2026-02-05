package spentcalories

import (
	"time"
	"strings"
	"fmt"
	"errors"
	"strconv"
	"log"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	StepsActivityTime := strings.Split(data,",")
	if len(StepsActivityTime)!=3{
		return 0,"",0,fmt.Errorf("%w",errors.New("Lenght doesnt match"))
	}
	Steps,err:=strconv.Atoi(StepsActivityTime[0])
	if Steps<=0{
		return 0,"",0,fmt.Errorf("%w",errors.New("Steps should be greater then zero"))
	}
	if err != nil{
		return 0,"",0,fmt.Errorf("%w",err)
	}
	Time,err:=time.ParseDuration(StepsActivityTime[2])
	if err != nil {
		return 0,"",0,fmt.Errorf("%w",err)
	}
	if Time <=0{
		return 0,"",0,fmt.Errorf("%w",errors.New("Invalid time"))
	}
	return Steps,StepsActivityTime[1],Time,nil
}

func distance(steps int, height float64) float64 {
	a := height*stepLengthCoefficient
	b := a*float64(steps)
	return b/mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0{
		return 0
	}
	return distance(steps,height)/duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	if data==""{
		log.Println(errors.New("некорректный формат данных"))
		return "",errors.New("некорректный формат данных")
	}

	if (weight<=0)||(height<=0){
		log.Println(errors.New("некорректный формат данных"))
		return "",errors.New("некорректный формат данных")
	}
	steps,str,duration,err:=parseTraining(data)
	if err != nil{
		return "",fmt.Errorf("%w",errors.New("Parse error"))
	}
	if steps <=0{
		log.Println(errors.New("некорректное количество шагов"))
		return "",errors.New("некорректное количество шагов")
	}
	switch {
	case str=="Бег":
		run,err:=RunningSpentCalories(steps,weight,height,duration)
		if err !=nil{
		log.Println(err)
		return "",err
		}
		result := fmt.Sprintf("Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",duration.Hours(),distance(steps,height),meanSpeed(steps,height,duration),run)
		return result, nil
	case str=="Ходьба":
		walk,err:=WalkingSpentCalories(steps,weight,height,duration)
		if err !=nil{
		log.Println(err)
		return "",err
		}
		result := fmt.Sprintf("Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",duration.Hours(),distance(steps,height),meanSpeed(steps,height,duration),walk)
		return result, nil
	default:
		log.Println("неизвестный тип тренировки")
		return "",errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if (steps<=0) || (weight<=0) || (height<=0) || (duration<=0){
		return 0,fmt.Errorf("%w",errors.New("Ivalid parametrs"))
	}
	return (weight*meanSpeed(steps,height,duration)*duration.Minutes())/minInH,nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if (steps<=0) || (weight<=0) || (height<=0) || (duration<=0){
		return 0,fmt.Errorf("%w",errors.New("Ivalid parametrs"))
	}
	Speed := meanSpeed(steps,height,duration)
	minute := duration.Minutes()
	return ((Speed*weight*minute)/minInH)*walkingCaloriesCoefficient,nil
}
