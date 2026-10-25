## Задачи
- [x] Создавать и открывать файл data.log в любом месте
- [x] Логика записи значений вида key_len`u32`, value_len`u32`, key, value в конец файла
- [x] Запись в дата-файл с определенного оффсета – не особо надо так-то, убираю
- [x] Создание индекса в памяти из файла
- [x] Чтение данных из файла по индексу
- [x] Обновление индекса после записи в файл
- [x] Инициализировать пакеты с тестами и бенчмарками, сконнектить с пакетами движков
- [ ] Тестировать код
  - [ ] ~~Добавить контейнер с ограниченными ресурсами для тестов, запуск тестов, бенчмарков~~
  - [ ] ~~Подумать над сбором метрик в контейнере~~
  - [ ] Придумать и выполнить тесты и бенчмарки для текущей реализации
    - [ ] Сделать утилитку, которая позволит заполнять бд определенным количеством ключей
    - [ ] **Throughput (Operations per Second, ops/sec)**
    Что: Количество операций (insert/read/update/delete) в секунду.
    Как: Из testing.B в бенчмарках: b.N / time. Под concurrency — используй sync.WaitGroup.
    Единицы: ops/sec (или KB/sec, MB/sec для bulk).
    Почему: Показывает общую производительность; влияние concurrency, locking, I/O batching.
    Percentiles: p50/p95/p99 для распределения.
    - [ ] **Latency (Operation Time)**
    Что: Время на одну операцию (от запроса до ответа).
    Как: time.Since(start) в коде; или из бенчмарков (ns/op).
    Единицы: ns, μs, ms.
    Почему: Критично для real-time; показывает bottlenecks (e.g., fsync замедляет на 10–100x).
    Percentiles: Обязательно p99 — tail latency от GC или disk contention.
    - [ ] **IOPS (I/O Operations Per Second)**
    Что: Количество дисковых операций (read/write) в секунду.
    Как: gopsutil/disk.IOCounters() (diff за интервал).
    Единицы: IOPS.
    Почему: Storage — I/O-bound; показывает, как архитектура влияет на disk load (e.g., LSM amplification).
    - [ ] **Bandwidth (I/O Throughput)**
    Что: Объём данных, читаемых/записываемых на диск в секунду.
    Как: gopsutil/disk.IOCounters() (read_bytes/write_bytes per sec).
    Единицы: KB/s, MB/s, GB/s.
    Почему: Для large objects; влияние compression, batching.
    - [ ] **CPU Usage**
    Что: Загрузка CPU процессом или системой.
    Как: gopsutil/cpu.Percent() (per core или total); разбить на user/system/idle.
    Единицы: % (peak, average).
    Почему: Показывает compute-intensive части (e.g., compaction CPU-bound); влияние atomic vs mutex.
    - [ ] **Memory Usage**
    Что: Потребление памяти (heap, stack, off-heap).
    Как: runtime.ReadMemStats() (HeapAlloc, HeapInuse, StackInuse); или gopsutil/process.MemoryInfo() (RSS, VMS).
    Единицы: MB/GB (peak, average, growth over time).
    Почему: Leaks, OOM; влияние caching, bloom filters (trade memory for speed).
    - [ ] **Allocations (Memory Allocations)**
    Что: Количество и объём аллокаций на операцию.
    Как: Из бенчмарков с -benchmem (allocs/op, B/op).
    Единицы: allocs/op, bytes/op.
    Почему: GC pressure; zero-allocation paths ускоряют на 20–50%.
    - [ ] **GC Metrics**
    Что: Время на GC, pauses, frequency.
    Как: runtime.ReadMemStats() (PauseTotalNs, NumGC).
    Единицы: ms/pause, GC/sec.
    Почему: GC — killer для latency; минимизируй allocs для low-pause.
    - [ ] **Disk Usage**
    Что: Размер файлов на диске, growth rate.
    Как: os.Stat(filename).Size(); gopsutil/disk.Usage() (used/free).
    Единицы: MB/GB, growth MB/op.
    Почему: Storage bloat; compaction/reclaim влияние.
    - [ ] **File Descriptors**
    Что: Количество открытых файлов/handles.
    Как: gopsutil/process.OpenFiles().
    Единицы: count (peak).
    Почему: Limits (ulimit); leaks от open files.
    - [ ] **Context Switches**
    Что: Количество переключений контекста (voluntary/involuntary).
    Как: gopsutil/process.NumCtxSwitches().
    Единицы: switches/sec.
    Почему: High concurrency; показывает scheduling overhead.
  - [ ] Создать воспроизводимый тестовый сервер без докера и других тяжелых доп. процессов
  - [ ] Добавить пайплайн для удобного тестирования
  - [ ] Добавить сбор, хранение, сравнение метрик между мажорными и минорными версиями движков после бенчмарков

## Обнаруженные проблемы
1. Может произойти такое, что я запишу ключ-значение в файл, а потом не смогу обновить индекс
```go
func (e *V0StorageEngine)Put(key, value string) error {
	err := e.writeValueByKey(key, value)
	if err != nil {
		return err
	}

	dataLogFileStat, err := e.dataLogFile.Stat()
	if err != nil {
		return err
	}

	err = e.updateIndex(key, dataLogFileStat.Size())
	if err != nil {
		return err
	}

	return nil
}
```
2. `dataLogFileStat, err := e.dataLogFile.Stat()` в `Put` наверняка будет долгим, надо будет протестировать и поменять на свойсво структуры движка
3. Подумать, как обрабатывать ошибку EOF при чтении из файла

## Функционал
1. Один файл с логами, в который мы только добавляем новые строки и ничего с ним больше не делаем
2. Значения по ключу мы выбираем как последний лог по данному ключу в файле
3. Индекс не храним нигде в постоянном хранилище, это только производная от файла, который мы полностью создаем в оперативной памяти при старте в виде `map[string]u32`, ключ – строка, значение – оффсет байтов файла, с которого начинается последняя актуальная строка для данного ключа
4. Добавляем/обновляем новое ключ-значение – обновляем индекс
5. В качестве оффсета используем именно количество байт до начала значения
6. Храним не строки, а непрерывный поток байтов
7. Пока воспринимаем движок как библиотеку, не обязательно сразу долгоживущий рантайм/сервер
8. ??? Делать только синхронную запись или конкурентную тоже
