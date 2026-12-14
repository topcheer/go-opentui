package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/topcheer/go-opentui/opentui"
)

func main() {
	mouse := flag.Bool("mouse", true, "enable terminal mouse capture")
	flag.Parse()

	opts := opentui.Options{Mouse: *mouse, Title: "go-opentui · storybook"}
	app := opentui.New(opts)
	total := len(newFixtures())
	index := 0
	buildStory(app, index)

	km := app.Keymap()
	show := func(i int) {
		index = ((i % total) + total) % total
		buildStory(app, index)
	}
	for i := 1; i <= total; i++ {
		n := i
		cmd := "story.goto." + strconv.Itoa(n)
		km.Bind(strconv.Itoa(n), cmd)
		km.On(cmd, func() { show(n - 1) })
	}
	km.Bind("ctrl+n", "story.next")
	km.On("story.next", func() { show(index + 1) })
	km.Bind("ctrl+p", "story.prev")
	km.On("story.prev", func() { show(index - 1) })
	km.Bind("ctrl+q", "app.quit")
	km.On("app.quit", app.Quit)
	km.Bind("ctrl+c", "app.quit")

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
