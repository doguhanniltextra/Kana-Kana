package srs

const (
	EndpointDecks        = "/decks"
	EndpointDeckByID     = "/decks/{deckID}"
	EndpointDeckCards    = "/decks/{deckID}/cards"
	EndpointDeckCardByID = "/decks/{deckID}/cards/{cardID}"
	EndpointResetCard    = "/decks/{deckID}/cards/{cardID}/reset"
	EndpointStudyDue     = "/study/due"
	EndpointStudyReview  = "/study/review"
)
