package httpapi

import "github.com/danielgtaylor/huma/v2"

// registerAPI wires every typed JSON endpoint. It is a fixed list with every
// area already in it, Foundation's first and then one line per feature:
// nobody appends. An area's operations live in its own routes_<area>.go.
func (s *Server) registerAPI(api huma.API) {
	// Foundation.
	s.registerSystem(api)
	s.registerSession(api)
	s.registerSettings(api)
	s.registerPeople(api)
	s.registerDevices(api)
	s.registerTodos(api)
	s.registerBoards(api)
	s.registerModules(api)
	s.registerNotices(api)

	// Features.
	s.registerChores(api)
	s.registerTasks(api)
	s.registerRewards(api)
	s.registerThemes(api)
	s.registerCalendar(api)
	s.registerWeather(api)
	s.registerWebhooks(api)
	s.registerMeals(api)
	s.registerGoals(api)
	s.registerYear(api)
	s.registerToday(api)
}
