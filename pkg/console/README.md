# pkg/console

Небольшая кроссплатформенная библиотека для построения CLI-приложений: команды и вложенные команды, флаги, позиционные аргументы, справка, цветной вывод, интерактивные меню и bash-автодополнение.

Пакет поддерживает Linux, macOS и Windows.

```go
import "go.osspkg.com/eco/pkg/console"
```

## Быстрый старт

```go
package main

import (
	"go.osspkg.com/eco/pkg/console"
)

func main() {
	app := console.New("myapp", "example CLI")

	app.AddCommand(
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("serve", "start HTTP server")
			c.Flag(func(f console.FlagsSetter) {
				f.StringVar("addr", ":8080", "listen address")
				f.Bool("tls", "enable TLS")
			})
			c.ExecFunc(func(addr string, tls bool) {
				console.Infof("starting on %s (tls=%v)", addr, tls)
			})
		}),
	)

	app.Exec()
}
```

`Exec()` разбирает `os.Args`, находит команду, вызывает её `ExecFunc` и обрабатывает `--help`.

## Команды

Команда создаётся через `console.NewCommand`, настраивается в callback и добавляется в приложение:

```go
app.AddCommand(
	console.NewCommand(func(c console.CommandSetter) {
		c.Setup("status", "show status")
		c.ExecFunc(func() {
			console.Infof("ok")
		})
	}),
)
```

Вложенные команды добавляются через `c.AddCommand(...)`:

```go
console.NewCommand(func(c console.CommandSetter) {
	c.Setup("db", "database management")
	c.AddCommand(
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("migrate", "apply migrations")
			c.ExecFunc(func() { console.Infof("migrations applied") })
		}),
	)
})
```

Порядок объявления и `Setup` важны: имя команды должно быть уникальным среди соседних команд. При дубликате или некорректном `ExecFunc` приложение завершится ошибкой при добавлении.

`RootCommand(cmd)` задаёт корневую команду вместо встроенной; ранее добавленные команды сохраняются.

## Флаги

Флаги объявляются внутри `c.Flag`:

```go
c.Flag(func(f console.FlagsSetter) {
	f.String("token", "access token")         // обязательный
	f.StringVar("addr", ":8080", "address")   // со значением по умолчанию
	f.Int("port", "server port")              // обязательный
	f.IntVar("retries", 3, "retry count")
	f.Float("ratio", "ratio value")           // обязательный
	f.FloatVar("scale", 1.5, "scale")
	f.Bool("debug", "debug mode")
})
```

Поддерживаемые формы записи:

- `--addr :9090` и `--addr=:9090`
- односимвольные имена: `-v`, при этом `-v` и `--v` разбираются одинаково
- булевы флаги: `--debug`, `--debug=true`, `--debug=false`; булев флаг не «съедает» следующее слово
- `--` завершает разбор флагов, всё после него считается позиционными аргументами

`ExecFunc` получает значения флагов в том порядке, в котором они объявлены:

```go
c.ExecFunc(func(addr string, tls bool) {
	// ...
})
```

Неизвестный флаг приводит к ошибке выполнения команды.

### Глобальные флаги

Глобальный флаг доступен всем командам и проверяется до выполнения команды:

```go
app.AddGlobal(console.NewCommand(func(c console.CommandSetter) {
	c.Setup("global", "global options")
	c.Flag(func(f console.FlagsSetter) {
		f.Bool("verbose", "print debug information")
	})
	c.ExecFunc(func(verbose bool) {
		console.ShowDebug(verbose)
	})
}))
```

После `console.ShowDebug(true)` функции `console.Debugf` начинают выводить сообщения.

## Позиционные аргументы

Чтобы команда принимала позиционные аргументы, первым параметром `ExecFunc` должен быть `[]string`, а при необходимости можно задать валидатор:

```go
c.ArgumentFunc(func(args []string) ([]string, error) {
	if len(args) == 0 {
		return nil, errors.New("at least one argument is required")
	}
	return args, nil
})

c.ExecFunc(func(args []string, upper bool) {
	// ...
})
```

`ArgumentFunc` вызывается только для команд, у которых `ExecFunc` первым аргументом принимает `[]string`. Функция может вернуть изменённый срез аргументов. Если валидатор вернул ошибку, команда завершится с сообщением `command [name] validate arguments: ...`.

## Контекст и отмена

Каждое выполнение команды получает `context.Context`. `Exec()` создаёт контекст, который отменяется по `Ctrl+C` (`os.Interrupt`) и `SIGTERM`; для управляемой отмены из внешнего кода используйте `ExecContext(ctx)`:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

app.ExecContext(ctx)
```

`ExecFunc` может принимать контекст первым аргументом (перед `[]string` и флагами):

```go
c.ExecFunc(func(ctx context.Context, addr string) {
	select {
	case <-ctx.Done():
		console.Infof("stopped: %v", ctx.Err())
		return
	case <-time.After(time.Second):
		console.Infof("listening on %s", addr)
	}
})
```

Для передачи значений из `AddGlobal` в вызываемую команду глобальный `ExecFunc` может вернуть новый контекст:

```go
type contextKey struct{}

app.AddGlobal(console.NewCommand(func(c console.CommandSetter) {
	c.Setup("global", "")
	c.Flag(func(f console.FlagsSetter) {
		f.Bool("verbose", "debug mode")
	})
	c.ExecFunc(func(ctx context.Context, verbose bool) context.Context {
		console.ShowDebug(verbose)
		return context.WithValue(ctx, contextKey{}, "value")
	})
}))

app.AddCommand(console.NewCommand(func(c console.CommandSetter) {
	c.Setup("run", "run command")
	c.ExecFunc(func(ctx context.Context) {
		console.Infof("value: %v", ctx.Value(contextKey{}))
	})
}))
```

Глобальные команды выполняются по порядку; контекст, возвращённый каждой из них, передаётся следующей и итоговой команде. Если глобальный `ExecFunc` не принимает контекст или ничего не возвращает, используется текущий контекст. `ExecFunc` может возвращать только `context.Context` (или ничего).

Порядок параметров `ExecFunc`: `context.Context` (необязательно), `[]string` (необязательно, требует `ArgumentFunc` или просто принимает позиционные аргументы), затем значения флагов в порядке их объявления.

## Справка

При передаче `--help` (в любом месте после команды или на верхнем уровне) печатается справка: описание, `SYNOPSIS`, флаги (глобальные помечаются `[GLOBAL]`) и список команд с отступами. После вывода справки процесс завершается с кодом `0`.

## Вывод и логи

Доступные функции выводят сообщения в stdout с ANSI-цветами и завершают строку переводом строки:

```go
console.Rawf("plain %s", "text")
console.Infof("info")
console.Warnf("warning")
console.Errorf("error")
console.Debugf("debug") // выводится только после ShowDebug(true)
```

Дополнительно:

- `console.Fatalf` / `console.FatalIfErr` / `console.FatalIfTrue` — выводят ошибку и завершают процесс с кодом `1`
- `console.WarnIfErr` / `console.RawIfErr` — выводят ошибку, если она не `nil`
- `console.ClearScreen()` — очищает терминал
- `console.IsInteractiveTerminal()` — проверяет, что stdin является терминалом

## Интерактивный ввод

`InteractiveMenu` показывает меню с навигацией стрелками. Управление: стрелки, `Enter` для выбора, `q` или `Ctrl+C` для выхода. В multi-choice режиме `Space` переключает выбор, `Enter` подтверждает выбор.

```go
console.InteractiveMenu{
	Title:       "Pick items",
	Items:       []string{"alpha", "beta", "gamma"},
	MultiChoice: true,
	MaxCols:     2,
	CallBack: func(selected ...string) {
		fmt.Println("selected:", selected)
	},
}.Run()
```

Меню требует интерактивный терминал (`IsInteractiveTerminal()`); на Linux/macOS используется `stty`, на Windows — Windows Console API. Для линейного ввода доступны:

```go
answer := console.Select("Continue?", []string{"y", "n"}, "y")
ok := console.SelectBool("Continue?", true)
```

## Автодополнение (bash)

`Complete(args)` возвращает подсказки для аргументов без имени программы; последний элемент — текущее (возможно пустое) слово:

```go
candidates := app.Complete([]string{"serve", "--"})
for _, c := range candidates {
	fmt.Printf("%s\t%s\n", c.Value, c.Description)
}
```

Он учитывает подкоманды, глобальные и локальные флаги и пропускает значения флагов. Для shell-автодополнения сгенерируйте скрипт:

```go
script, err := app.CompletionScript("bash")
```

Добавьте в приложение команду, печатающую скрипт:

```go
app.AddCommand(console.NewCommand(func(c console.CommandSetter) {
	c.Setup("completion", "print shell completion script")
	c.Flag(func(f console.FlagsSetter) {
		f.StringVar("shell", "bash", "target shell")
	})
	c.ExecFunc(func(shell string) {
		script, err := app.CompletionScript(shell)
		if err != nil {
			console.Fatalf("%s", err)
		}
		fmt.Print(script)
	})
}))
```

Подключение в bash:

```bash
source <(myapp completion --shell bash)
```

Скрипт вызывает скрытую команду `myapp __complete ...`, которую `Exec()` обрабатывает автоматически. Сейчас поддерживается только `bash`; для других оболочек `CompletionScript` возвращает ошибку.

## Полный пример

Рабочий пример со всеми возможностями находится в [`examples/internal/console/main.go`](../../examples/internal/console/main.go):

```bash
go run ./examples/internal/console --help
go run ./examples/internal/console serve --addr :9090 --tls
go run ./examples/internal/console wait
go run ./examples/internal/console completion --shell bash
```
