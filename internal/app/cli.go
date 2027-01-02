package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// CLI runs the commands a person types on the host. They talk to the
// database directly, so they work on an empty one and with no server running:
// that is how the first parent and the first screen come to exist.
type CLI struct {
	// Version is the build version.
	Version string
	// Log receives progress, such as migrations run by seed --reset --database <name>.
	Log *slog.Logger
	// In is read for a PIN when --pin is not given.
	In io.Reader
	// Out receives the answer: an enroll link, a confirmation.
	Out io.Writer
}

// Usage is the one-line form of each host command.
const Usage = `  homedashboard seed [--reset --database <name>] [--theme everyday]
  homedashboard device add <name> [--kind wall|browser]
  homedashboard parent add <name> [--pin 1234]
  homedashboard pin reset <name> [--pin 1234]
  homedashboard away off
  homedashboard seal check`

// said is an error that is a sentence for the owner, printed as it stands.
type said string

func (s said) Error() string { return string(s) }

// errUsage marks a command line that could not be read.
var errUsage = errors.New("usage")

// Handles reports whether args names a command CLI runs.
func Handles(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "seed", "device", "parent", "pin", "away", "seal":
		return true
	default:
		return false
	}
}

// Run reads the configuration, connects, and runs one command.
func (c CLI) Run(ctx context.Context, args []string) error {
	// Read the command line before connecting to anything, so a typo is a
	// usage message and not a database error.
	positional, flags, err := splitArgs(args)
	if err != nil {
		return err
	}
	if len(positional) == 2 && positional[0] == "seal" && positional[1] == "check" {
		return c.sealCheckFromEnv(ctx, flags)
	}
	if !known(positional) {
		return fmt.Errorf("%w:\n%s", errUsage, Usage)
	}

	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	a, err := New(ctx, cfg, c.Version, c.Log)
	if err != nil {
		return err
	}
	defer a.Close()
	return c.run(ctx, a, positional, flags)
}

// known reports whether the words name a command, with the name it needs.
// There is no "away on": the way in is a parent's PIN.
func known(positional []string) bool {
	if len(positional) == 2 {
		return positional[0] == "away" && positional[1] == "off"
	}
	if len(positional) == 1 {
		return positional[0] == "seed"
	}
	if len(positional) < 3 {
		return false
	}
	switch positional[0] + " " + positional[1] {
	case "device add", "parent add", "pin reset":
		return true
	default:
		return false
	}
}

// run runs one command against an assembled app.
func (c CLI) run(ctx context.Context, a *App, positional []string, flags map[string]string) error {
	if !known(positional) {
		return fmt.Errorf("%w:\n%s", errUsage, Usage)
	}
	if positional[0] == "seed" {
		return c.seed(ctx, a, flags)
	}
	if positional[0] == "away" {
		return c.awayOff(ctx, a, flags)
	}
	name := strings.Join(positional[2:], " ")
	switch positional[0] {
	case "device":
		return c.deviceAdd(ctx, a, name, flags)
	case "parent":
		return c.parentAdd(ctx, a, name, flags)
	default:
		return c.pinReset(ctx, a, name, flags)
	}
}

// boolFlags are the flags that take no value.
var boolFlags = map[string]bool{"reset": true}

// splitArgs separates flags from the words around them, wherever the flags
// sit: "device add Kitchen --kind browser" and "device add --kind browser
// Kitchen" are the same command. A flag is --name value or --name=value.
func splitArgs(args []string) (positional []string, flags map[string]string, err error) {
	flags = map[string]string{}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if !strings.HasPrefix(arg, "--") {
			positional = append(positional, arg)
			continue
		}
		name, value, hasValue := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		switch {
		case boolFlags[name]:
			if hasValue {
				return nil, nil, fmt.Errorf("%w: --%s takes no value", errUsage, name)
			}
			value = "true"
		case !hasValue:
			if len(args) == 0 {
				return nil, nil, fmt.Errorf("%w: --%s needs a value", errUsage, name)
			}
			value, args = args[0], args[1:]
		}
		flags[name] = value
	}
	return positional, flags, nil
}

// onlyFlags refuses a flag the command does not take, so a typo is not
// silently ignored.
func onlyFlags(flags map[string]string, allowed ...string) error {
	for name := range flags {
		known := false
		for _, a := range allowed {
			known = known || a == name
		}
		if !known {
			return fmt.Errorf("%w: unknown flag --%s", errUsage, name)
		}
	}
	return nil
}

// awayOff turns away mode off for whoever has the host, when no parent can:
// nobody is locked out of their own walls. The running server's open screens
// hear of it at once, and Admin's log says the command did it.
func (c CLI) awayOff(ctx context.Context, a *App, flags map[string]string) error {
	if err := onlyFlags(flags); err != nil {
		return err
	}
	if err := a.EnsureSchema(ctx); err != nil {
		return err
	}
	if _, err := a.DB.AwaySet(ctx, store.AwayParams{Away: false}); err != nil {
		return err
	}
	a.Bus.Tell(ctx, a.DB, events.Event{Type: "away.changed", Topics: []string{"session"}})
	if err := c.print("Away is off.\n"); err != nil {
		return err
	}
	return kit.Record(ctx, a.Modules.Deps(), kit.Entry{
		Module: "platform", Kind: "away-off",
		Title:  "Ran homedashboard away off",
		Detail: "Away is off. Someone on the host ran the command.",
	})
}

func (c CLI) seed(ctx context.Context, a *App, flags map[string]string) error {
	if err := onlyFlags(flags, "reset", "database", "theme"); err != nil {
		return err
	}
	if _, named := flags["database"]; named && !flagSet(flags, "reset") {
		return fmt.Errorf("%w: --database goes with --reset:\n%s", errUsage, Usage)
	}
	if !flagSet(flags, "reset") {
		// --reset recreates the schema itself; without it the schema must
		// already be there.
		if err := a.EnsureSchema(ctx); err != nil {
			return err
		}
	}
	result, err := seed.Run(ctx, a.DB, a.Clock, a.Auth, a.Log, seed.Options{
		Reset:    flagSet(flags, "reset"),
		Database: flags["database"],
		Theme:    flags["theme"],
	}, a.Modules.SeedSteps())
	if err != nil {
		return err
	}
	var out strings.Builder
	out.WriteString("Seeded the sample family.\n\n")
	fmt.Fprintf(&out, "Open this link on the wall to enroll it as %q. It works once and lapses in an hour.\n\n%s\n\n", seed.WallDeviceName, result.EnrollURL)
	out.WriteString("Sample PINs, to change in Admin:\n")
	for _, p := range result.PINs {
		fmt.Fprintf(&out, "  %s  %s\n", p.Name, p.PIN)
	}
	return c.print(out.String())
}

// print writes a command's answer.
func (c CLI) print(text string) error {
	if _, err := io.WriteString(c.Out, text); err != nil {
		return fmt.Errorf("write the answer: %w", err)
	}
	return nil
}

func flagSet(flags map[string]string, name string) bool { return flags[name] == "true" }

func (c CLI) deviceAdd(ctx context.Context, a *App, name string, flags map[string]string) error {
	if err := onlyFlags(flags, "kind"); err != nil {
		return err
	}
	kind := flags["kind"]
	if kind == "" {
		kind = "wall"
	}
	if kind != "wall" && kind != "browser" {
		return fmt.Errorf("%w: --kind is wall or browser, not %q", errUsage, kind)
	}
	if err := a.EnsureSchema(ctx); err != nil {
		return err
	}
	device, code, err := a.Auth.DeviceAdd(ctx, store.DeviceParams{Name: name, Kind: kind})
	if errors.Is(err, store.ErrConflict) {
		return fmt.Errorf("there is already a device called %q", name)
	}
	if err != nil {
		return err
	}
	return c.print(fmt.Sprintf("Added the %s device %q.\n\nOpen this link on it to enroll it. It works once and lapses in an hour; ask for a new one if it does not.\n\n%s\n",
		device.Kind, device.Name, a.Auth.EnrollURL(code)))
}

func (c CLI) parentAdd(ctx context.Context, a *App, name string, flags map[string]string) error {
	if err := onlyFlags(flags, "pin"); err != nil {
		return err
	}
	pin, err := c.pin(flags)
	if err != nil {
		return err
	}
	if err := a.EnsureSchema(ctx); err != nil {
		return err
	}
	person, err := a.Auth.ParentAdd(ctx, name, pin)
	if errors.Is(err, auth.ErrNoFreeColor) {
		return said("All eight colors are taken. Remove a person or change a color first.")
	}
	if errors.Is(err, store.ErrPersonNameTaken) {
		return fmt.Errorf("there is already someone called %q", name)
	}
	if err != nil {
		return err
	}
	return c.print(fmt.Sprintf("Added %s as a parent. The initial and color can be changed in Admin.\n", person.Name))
}

func (c CLI) pinReset(ctx context.Context, a *App, name string, flags map[string]string) error {
	if err := onlyFlags(flags, "pin"); err != nil {
		return err
	}
	pin, err := c.pin(flags)
	if err != nil {
		return err
	}
	if err := a.EnsureSchema(ctx); err != nil {
		return err
	}
	person, err := a.Auth.PinReset(ctx, name, pin)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("there is nobody called %q", name)
	}
	if err != nil {
		return err
	}
	return c.print(fmt.Sprintf("%s has a new PIN, and is signed out everywhere.\n", person.Name))
}

// pin takes the PIN from --pin, or asks for it. Asking keeps it out of the
// shell history; it is echoed, which on a host only the family reaches is
// the lesser problem.
func (c CLI) pin(flags map[string]string) (string, error) {
	pin, given := flags["pin"]
	if !given {
		if err := c.print("PIN (4 to 8 digits): "); err != nil {
			return "", err
		}
		line, err := bufio.NewReader(c.In).ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("read the PIN: %w", err)
		}
		pin = strings.TrimSpace(line)
	}
	if !auth.ValidPIN(pin) {
		return "", auth.ErrInvalidPIN
	}
	return pin, nil
}
