package routes

import (
	"go.laravel.com/routing"

	"app/handlers/connections"
	"app/handlers/directory"
	"app/handlers/groups"
	"app/handlers/messages"
	"app/handlers/moderation"
	"app/handlers/posts"
	"app/handlers/profiles"
)

func registerProfiles(route *routing.Router) {
	route.Get("/profiles/me", profiles.Me)
	route.Put("/profiles/me", profiles.UpdateMe)
	route.Post("/profiles/me/photo", profiles.StorePhoto)
	route.Get("/profiles/me/completeness", profiles.Completeness)
	route.Get("/profiles/me/visibility", profiles.Visibility)
	route.Put("/profiles/me/visibility", profiles.UpdateVisibility)

	route.Post("/profiles/me/employments", profiles.StoreEmployment)
	route.Put("/profiles/me/employments/{employment}", profiles.UpdateEmployment)
	route.Delete("/profiles/me/employments/{employment}", profiles.DestroyEmployment)

	route.Post("/profiles/me/educations", profiles.StoreEducation)
	route.Put("/profiles/me/educations/{education}", profiles.UpdateEducation)
	route.Delete("/profiles/me/educations/{education}", profiles.DestroyEducation)

	route.Post("/profiles/me/skills", profiles.StoreSkill)
	route.Delete("/profiles/me/skills/{skill}", profiles.DestroySkill)

	route.Post("/profiles/me/links", profiles.StoreLink)
	route.Delete("/profiles/me/links/{link}", profiles.DestroyLink)
}

func registerDirectory(route *routing.Router) {
	route.Get("/directory/alumni", directory.Index)
	route.Get("/directory/alumni/{profile}", directory.Show)
	route.Get("/directory/search", directory.Search)
	route.Get("/directory/facets", directory.Facets)
	route.Get("/directory/saved", directory.Saved)
	route.Post("/directory/saved", directory.StoreSaved)
	route.Delete("/directory/saved/{profile}", directory.DestroySaved)
}

func registerConnections(route *routing.Router) {
	route.Get("/connections", connections.Index)
	route.Post("/connections", connections.Store)
	route.Get("/connections/requests", connections.Requests)
	route.Post("/connections/requests/{request}/accept", connections.Accept)
	route.Post("/connections/requests/{request}/decline", connections.Decline)
	route.Post("/connections/requests/{request}/cancel", connections.Cancel)
	route.Get("/connections/suggestions", connections.Suggestions)
	route.Get("/connections/blocks", connections.Blocks)
	route.Post("/connections/blocks", connections.StoreBlock)
	route.Delete("/connections/blocks/{block}", connections.DestroyBlock)
}

func registerCommunity(route *routing.Router) {
	route.Get("/posts", posts.Index)
	route.Post("/posts", posts.Store)
	route.Get("/posts/{post}", posts.Show)
	route.Put("/posts/{post}", posts.Update)
	route.Delete("/posts/{post}", posts.Destroy)
	route.Get("/posts/{post}/comments", posts.Comments)
	route.Post("/posts/{post}/comments", posts.StoreComment)
	route.Delete("/comments/{comment}", posts.DestroyComment)
	route.Post("/posts/{post}/reactions", posts.React)
	route.Post("/posts/{post}/share", posts.Share)
	route.Post("/posts/{post}/report", posts.Report)
	route.Post("/posts/{post}/hide", posts.Hide)
	route.Post("/posts/{post}/restore", posts.Restore)

	route.Get("/groups", groups.Index)
	route.Post("/groups", groups.Store)
	route.Get("/groups/{group}", groups.Show)
	route.Put("/groups/{group}", groups.Update)
	route.Delete("/groups/{group}", groups.Destroy)
	route.Post("/groups/{group}/join", groups.Join)
	route.Post("/groups/{group}/leave", groups.Leave)

	route.Get("/moderation/reports", moderation.Index)
	route.Post("/moderation/reports/{report}/resolve", moderation.Resolve)
	route.Post("/moderation/reports/{report}/dismiss", moderation.Dismiss)
}

func registerMessaging(route *routing.Router) {
	route.Get("/messages/conversations", messages.Index)
	route.Post("/messages/conversations", messages.Store)
	route.Get("/messages/conversations/{conversation}", messages.Show)
	route.Get("/messages/conversations/{conversation}/messages", messages.Messages)
	route.Post("/messages/conversations/{conversation}/messages", messages.StoreMessage)
	route.Post("/messages/conversations/{conversation}/read", messages.Read)
	route.Delete("/messages/{message}", messages.DestroyMessage)
	route.Post("/messages/{message}/report", messages.Report)
}
