package main
import (
"github.com/ibrahaknazarov/deck"
"fmt"
"strings"
)

type Hand []deck.Card 

func (h Hand) String() string {
strs := make([]string, len(h))
for i, card := range h {
strs[i] = card.String()
}
return "[" + strings.Join(strs, ",") + "]"
}




func main() {
cards := deck.Shuffle(deck.Deck(3))
var card deck.Card
var player, dealer Hand
for _, hand:= range []*Hand{&player,&dealer} {
for i := 0; i < 2; i++ {
card, cards = deck.Draw(cards)
*hand = append(*hand, card)
}
}
fmt.Println("Player: ", player)
fmt.Println("Dealer: ", dealer)
}
