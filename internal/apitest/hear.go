package apitest

import "github.com/coltoneshaw/homedashboard/internal/home"

// Watch puts a watcher on a module, as one of its services would be. Call it
// before the requests whose effect it listens to.
func (ts *Env) Watch(module string, w home.IntegrationWatcher) {
	ts.Src.Watchers = append(ts.Src.Watchers, home.ModuleWatcher{Module: module, Watcher: w})
}
