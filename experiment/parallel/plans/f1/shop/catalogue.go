package shop

// The commands on products, codes and warehouses. Each gives the shop after it or, with an error, the same that it received. The
// errors are tried in the order in which they are listed.

// addProduct makes the product, or gives another name, price and tax to the one there is, whose Bulk stays. Errors: soldByKilo or
// soldByUnit, what the one there is is, if the command says the other.
func addProduct(s Shop, c AddProduct) (Shop, error) { panic("part 2") }

// addBulk adds the price, or puts it in the place of the one of the same From. Errors: noProduct, soldByUnit.
func addBulk(s Shop, c AddBulk) (Shop, error) { panic("part 2") }

// addCode adds the code, or puts it in the place of the one of the same name. Error: noProduct, for the first that there is not.
func addCode(s Shop, c AddCode) (Shop, error) { panic("part 2") }

// addWarehouse adds it after the others. Error: warehouseExists.
func addWarehouse(s Shop, c AddWarehouse) (Shop, error) { panic("part 2") }

// receive only adds what arrives: whoever calls it looks then at the orders that wait. Errors: noProduct, noWarehouse, soldByUnit.
func receive(s Shop, c Receive) (Shop, error) { panic("part 2") }

// move takes from what is free in From. From and To may be the same, and then nothing changes. Errors: noProduct, noWarehouse for From,
// noWarehouse for To, soldByUnit, notEnoughIn.
func move(s Shop, c Move) (Shop, error) { panic("part 2") }
