package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
    // Создаем WaitGroup
    var wg sync.WaitGroup
    
    // Количество горутин, которые мы запустим
    workerCount := 5
    
    fmt.Printf("Запускаем %d рабочих горутин...\n", workerCount)
    
    // Запускаем несколько горутин
    for i := 1; i <= workerCount; i++ {
        // Увеличиваем счетчик WaitGroup на 1
        // Должно быть выполнено ДО запуска горутины
        wg.Add(1)
        
        // Запускаем горутину
        go worker(i, &wg)
    }
    
    fmt.Println("Основная горутина: жду завершения всех рабочих...")
    
    // Блокируемся, пока счетчик WaitGroup не станет равным 0
    wg.Wait()
    
    fmt.Println("Все горутины завершили работу!")
    fmt.Println("Основная горутина: продолжаю выполнение...")
}

// Функция-воркер, принимает WaitGroup по указателю
func worker(id int, wg *sync.WaitGroup) {
    // Уменьшаем счетчик WaitGroup на 1 при завершении горутины
    // Выполняется с помощью defer, чтобы гарантировать выполнение даже при панике
    defer wg.Done()
    
    fmt.Printf("Рабочий %d: начинаю работу\n", id)
    
    // Имитируем работу (например, HTTP запрос, вычисления и т.д.)
    time.Sleep(time.Duration(id) * time.Second)
    
    fmt.Printf("Рабочий %d: завершил работу\n", id)
}