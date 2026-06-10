package main

import (
	"context"
	"flag"
	"fmt"
	"monitor/internal/monitor"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	seconds := flag.Int("period", 5, "период опроса в секундах")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Формат использования: \nmonitor --period=[duration] \"[url1]\" \"[url2]\" ... \"[urln]\" \n\n")
		fmt.Fprintf(os.Stderr, "Параметры:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nПример:\n")
		fmt.Fprintf(os.Stderr, "monitor --period=5 \"https://wttr.in/Moscow?format=3\" \"https://httpbin.org/delay/3\" \"https://httpbin.org/delay/7\"\n")
	}

	flag.Parse()

	if *seconds <= 0 {
		fmt.Fprintln(os.Stderr, "Ошибка: период опроса должен быть больше 0")
		os.Exit(1)
	}

	urls := flag.Args()
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "Ошибка: должен быть задан хотя бы один URL для старта мониторинга")
		fmt.Fprintf(os.Stderr, "Используйте флаг -h для справки\n")
		os.Exit(1)
	}

	period := time.Duration(*seconds) * time.Second
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := monitor.NewMonitor(period, urls)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		cancel()
		signal.Stop(stop)
	}()

	m.Run(ctx)
}
