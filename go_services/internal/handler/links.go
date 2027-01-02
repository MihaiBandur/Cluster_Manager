package handler

import (
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/httpx"
)

// itemLinks self si parent pentru oricine actiunile doar pentru admin
func itemLinks(collectionPath string, id bson.ObjectID, identity auth.Identity) httpx.Links {
	self := collectionPath + "/" + id.Hex()
	links := httpx.Links{
		"self":   {Href: self},
		"parent": {Href: collectionPath},
	}
	if identity.IsAdmin() {
		links["edit"] = httpx.Link{Href: self, Type: http.MethodPut}
		links["delete"] = httpx.Link{Href: self, Type: http.MethodDelete}
	}
	return links
}

// addCollectionLinks completeaza link-urile unei colectii parent e punctul de intrare
// iar create (POST) apare doar pentru admin.
func addCollectionLinks(links httpx.Links, collectionPath string, identity auth.Identity) {
	links["parent"] = httpx.Link{Href: basePath}
	if identity.IsAdmin() {
		links["create"] = httpx.Link{Href: collectionPath, Type: http.MethodPost}
	}
}

// deletedLinks: dupa DELETE resursa nu mai exista, deci ramane doar drumul inapoi la colectie.
func deletedLinks(collectionPath string) httpx.Links {
	return httpx.Links{"parent": {Href: collectionPath}}
}

// Link-uri pentru sub-colectii

// relationLinks sunt link-urile unui element dintr-o sub-colectie, .
func relationLinks(subPath string, targetID bson.ObjectID, rel, targetCollection string, identity auth.Identity) httpx.Links {
	self := subPath + "/" + targetID.Hex()
	links := httpx.Links{
		"self":   {Href: self},
		"parent": {Href: subPath},
		rel:      {Href: targetCollection + "/" + targetID.Hex()},
	}
	if identity.IsAdmin() {
		links["delete"] = httpx.Link{Href: self, Type: http.MethodDelete}
	}
	return links
}

// addSubCollectionLinks: parent e resursa care contine lista
//
//	adminul primeste si optiunea sa mai adauge o resursa in colectie
func addSubCollectionLinks(links httpx.Links, ownerPath, subPath, param string, identity auth.Identity) {
	links["parent"] = httpx.Link{Href: ownerPath}
	if identity.IsAdmin() {
		links["add"] = httpx.Link{Href: subPath + "/{" + param + "}", Type: http.MethodPut, Templated: true}
	}
}

// computerLinks: link-urile unui calculator plus navigarea catre sub-colectiile lui
func computerLinks(id bson.ObjectID, identity auth.Identity) httpx.Links {
	links := itemLinks(computersPath, id, identity)
	self := links["self"].Href
	links["scripts"] = httpx.Link{Href: self + "/scripts"}
	if identity.IsAdmin() {
		links["users"] = httpx.Link{Href: self + "/users"}
	}
	return links
}

// clusterLinks: link-urile unui cluster plus navigarea catre sub-colectiile lui
func clusterLinks(id bson.ObjectID, identity auth.Identity) httpx.Links {
	links := itemLinks(clustersPath, id, identity)
	self := links["self"].Href
	links["computers"] = httpx.Link{Href: self + "/computers"}
	links["scripts"] = httpx.Link{Href: self + "/scripts"} // configuratia comuna (SP 1.2)
	if identity.IsAdmin() {
		links["users"] = httpx.Link{Href: self + "/users"}
	}
	if identity.IsMaintainer() {
		links["run"] = httpx.Link{Href: self + "/scripts/{scriptId}/tasks", Type: http.MethodPost, Templated: true}
	}
	return links
}
