package script

import "shop/internal/shop"

// action does a command in a shop, and gives the lines that it answers. If it gives an error, it changed nothing.
type action func(s *shop.Shop) ([]string, error)

// form is how a command is read, and whether it changes something or only asks.
type form struct {
	changes bool
	read    func(a *arguments) action
}

// forms are those of all the commands, by their first word.
var forms = map[string]form{
	"product": {changes: true, read: readProduct},
	"bulk":    {changes: true, read: readBulk},
	"list":    {changes: true, read: readList},
	"assign":  {changes: true, read: readAssign},
	"code":    {changes: true, read: readCode},

	"warehouse": {changes: true, read: readWarehouse},
	"receive":   {changes: true, read: readReceive},
	"move":      {changes: true, read: readMove},
	"minimum":   {changes: true, read: readMinimum},
	"stock":     {changes: false, read: readStock},
	"history":   {changes: false, read: readHistory},

	"order":  {changes: true, read: readOrder},
	"add":    {changes: true, read: readAdd},
	"remove": {changes: true, read: readRemove},
	"use":    {changes: true, read: readUse},
	"place":  {changes: true, read: readPlace},
	"ship":   {changes: true, read: readShip},
	"cancel": {changes: true, read: readCancel},
	"return": {changes: true, read: readReturn},
	"show":   {changes: false, read: readShow},
	"orders": {changes: false, read: readOrders},

	"pay":       {changes: true, read: readPay},
	"limit":     {changes: true, read: readLimit},
	"balance":   {changes: false, read: readBalance},
	"customers": {changes: false, read: readCustomers},

	"supplier":  {changes: true, read: readSupplier},
	"buy":       {changes: true, read: readBuy},
	"arrive":    {changes: true, read: readArrive},
	"drop":      {changes: true, read: readDrop},
	"purchases": {changes: false, read: readPurchases},

	"report": {changes: false, read: readReport},
}

// command is a line that was understood.
type command struct {
	changes bool
	do      action
}

// parse reads a command. A line that is not of the form of any is errBadCommand.
func parse(line string) (command, error) {
	words, ok := split(line)
	if !ok || len(words) == 0 || words[0].quoted {
		return command{}, errBadCommand
	}
	f, ok := forms[words[0].text]
	if !ok {
		return command{}, errBadCommand
	}
	a := &arguments{rest: words[1:], bad: false}
	do := f.read(a)
	if err := a.end(); err != nil {
		return command{}, err
	}
	return command{changes: f.changes, do: do}, nil
}
