package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type TViewOutput struct {
	app          *tview.Application
	frame        *tview.Frame
	view         *tview.TextView
	input        *tview.InputField
	mu           sync.Mutex
	onSubmit     func(query string)
	initialQuery string
	onClear      func()
}

func NewTViewOutput() *TViewOutput {
	app := tview.NewApplication()

	view := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(true).
		SetChangedFunc(func() {
			app.Draw()
		})
	view.SetBorder(true).
		SetBorderColor(tcell.ColorBlue)

	input := tview.NewInputField().
		SetPlaceholder("Type your message and press Enter...").
		SetPlaceholderStyle(tcell.StyleDefault.Background(tcell.ColorBlack)).
		SetFieldStyle(tcell.StyleDefault.Background(tcell.ColorBlack)).
		SetFieldBackgroundColor(tcell.ColorBlack)

	content := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(view, 0, 1, false).
		AddItem(input, 1, 0, true)

	frame := tview.NewFrame(content).
		SetBorders(1, 1, 1, 1, 2, 2).
		AddText("╔══════════════════════════════════════════════════════════════════════╗", true, tview.AlignCenter, tcell.ColorBlue).
		AddText("║                        🚀 GoGent - AI Agent                          ║", true, tview.AlignCenter, tcell.ColorBlue).
		AddText("╚══════════════════════════════════════════════════════════════════════╝", true, tview.AlignCenter, tcell.ColorBlue).
		AddText("Ctrl+C: Exit | /clear: New Chat | ↑↓: Scroll", false, tview.AlignCenter, tcell.ColorGray)

	app.EnableMouse(true)

	return &TViewOutput{
		app:   app,
		frame: frame,
		view:  view,
		input: input,
	}
}

func (o *TViewOutput) App() *tview.Application {
	return o.app
}

func (o *TViewOutput) SetOnSubmit(fn func(query string)) {
	o.mu.Lock()
	o.onSubmit = fn
	o.mu.Unlock()
}

func (o *TViewOutput) SetOnClear(fn func()) {
	o.mu.Lock()
	o.onClear = fn
	o.mu.Unlock()
}

func (o *TViewOutput) setupInputHandler() {
	o.input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			text := o.input.GetText()
			if text != "" {
				o.input.SetText("")
				if text == "/clear" || text == "/new" {
					o.view.SetText("[blue]Chat cleared. Starting fresh conversation.\n")
					if o.onClear != nil {
						go o.onClear()
					}
					return
				}
				if o.onSubmit != nil {
					go o.onSubmit(text)
				}
			}
		}
	})
}

func (o *TViewOutput) append(text string) {
	o.view.Write([]byte(text))
	o.view.ScrollToEnd()
}

func (o *TViewOutput) queueWrite(text string) {
	o.app.QueueUpdateDraw(func() {
		o.append(text)
	})
}

func (o *TViewOutput) Write(format string, args ...any) {
	o.queueWrite(fmt.Sprintf(format, args...))
}

func (o *TViewOutput) WriteUserInput(input string) {
	text := fmt.Sprintf("\n[black:green]  👤 YOU  [-:-:-]\n[green]%s\n", input)
	o.queueWrite(text)
}

func (o *TViewOutput) WriteToolCall(name string, args map[string]any) {
	argsJSON, _ := json.MarshalIndent(args, "", "  ")
	text := fmt.Sprintf("\n[black:orange]  🔧 %s  [-:-:-]\n[orange::b]Arguments:[-:-]\n%s\n", name, string(argsJSON))
	o.queueWrite(text)
}

func (o *TViewOutput) WriteToolResult(name string, result string, err error) {
	var text string
	if err != nil {
		text = fmt.Sprintf("\n[black:red]  ❌ ERROR  [-:-:-]\n[red]%s\n", err.Error())
	} else {
		truncated := result
		if len(truncated) > 500 {
			truncated = truncated[:500] + "..."
		}
		text = fmt.Sprintf("\n[black:darkgreen]  ✅ RESULT  [-:-:-]\n%s\n", truncated)
	}
	o.queueWrite(text)
}

func (o *TViewOutput) WriteThought(content string) {
	o.queueWrite(fmt.Sprintf("\n[black:teal]  💭 THOUGHT  [-:-:-]\n[teal]%s\n", content))
}

func (o *TViewOutput) WriteReasoning(content string) {
	truncated := content
	if len(truncated) > 500 {
		truncated = truncated[:500] + "..."
	}
	o.queueWrite(fmt.Sprintf("\n[black:purple]  🧠 REASONING  [-:-:-]\n[purple]%s\n", truncated))
}

func (o *TViewOutput) WriteFinal(content string) {
	o.queueWrite(fmt.Sprintf("\n[black:blue]  📝 FINAL  [-:-:-]\n[blue]%s\n", content))
}

func (o *TViewOutput) WriteAgentStart(name, task string) {
	o.queueWrite(fmt.Sprintf("\n[black:darkblue]  🚀 AGENT: %s  [-:-:-]\n[blue]📋 TASK: %s\n", name, task))
}

func (o *TViewOutput) SetInitialQuery(query string) {
	o.initialQuery = query
}

func (o *TViewOutput) RunChat(ctx context.Context, runFunc func(ctx context.Context, query string) error) {
	o.append("[blue]Welcome to GoGent! Type your message and press Enter.\n")
	o.append("[gray]Type /clear to start a new conversation.\n")

	o.SetOnSubmit(func(query string) {
		if query == "" {
			return
		}
		o.WriteUserInput(query)
		if err := runFunc(ctx, query); err != nil {
			o.queueWrite(fmt.Sprintf("\n[red]Error: %s\n", err.Error()))
		}
	})

	o.setupInputHandler()

	go func() {
		<-ctx.Done()
		o.app.Stop()
	}()

	modal := tview.NewModal().
		SetText("Welcome to GoGent!\n\nYour AI-powered agent assistant.\n\nPress Start to begin.").
		AddButtons([]string{"Start", "Quit"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			if buttonLabel == "Quit" {
				o.app.Stop()
				return
			}
			o.app.SetRoot(o.frame, true).SetFocus(o.input)
			if o.initialQuery != "" {
				go func() {
					time.Sleep(200 * time.Millisecond)
					o.WriteUserInput(o.initialQuery)
					if err := runFunc(ctx, o.initialQuery); err != nil {
						o.queueWrite(fmt.Sprintf("\n[red]Error: %s\n", err.Error()))
					}
				}()
			}
		})

	if err := o.app.SetRoot(modal, true).SetFocus(modal).Run(); err != nil {
		panic(err)
	}
}

func countLines(s string) int {
	return strings.Count(s, "\n") + 1
}
