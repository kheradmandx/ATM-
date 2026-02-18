package main

import "fmt"

func main() {
	var ballance float64 = 100000
	fmt.Println("your account ballance is :", ballance)
	fmt.Println("press 1 to withdraw")
	fmt.Println("press 2 to deposit")
	fmt.Println("press 3 to transfer")
	fmt.Println("press 4 for remain balance")
	fmt.Println("press 5 to pay the bills")
	var choose int
	fmt.Scan(&choose)
	switch choose {
	case 1:
		var withdrawAmount float64
		fmt.Println("how much do you want to withdraw?")
		fmt.Scan(&withdrawAmount)
		remainingMoney := ballance - withdrawAmount
		if ballance >= withdrawAmount {
			fmt.Println("your ballance is : ", remainingMoney)
		} else {
			fmt.Println("not enough money")
		}
	case 2:
		var depositAmount float64
		fmt.Println("how much do you want to deposit?")
		fmt.Scan(&depositAmount)
		remainingMoney2 := ballance + depositAmount
		fmt.Println("your ballance is : ", remainingMoney2)
	case 3:
		fmt.Println("comming soon")
	case 4:
		var remainbalance float64
		remainbalance = 100000
		fmt.Println("your remain balance:", remainbalance)
	case 5:
		var BillType int8
		fmt.Println("select the type of the bill : ")
		fmt.Println("press 1 for electricity bill")
		fmt.Println("press 2 for water bill")
		fmt.Println("press 3 for gas bill")
		fmt.Scan(&BillType)
		switch BillType {
		case 1:
			var elcbill float64
			fmt.Println("How much is the bill ?")
			fmt.Scan(&elcbill)
			if ballance >= elcbill {
				remain := ballance - elcbill
				fmt.Println("Your balance is :", remain)
			} else {
				fmt.Println("not enough money")
			}
		case 2:
			var waterbill float64
			fmt.Println("How much is the bill ?")
			fmt.Scan(&waterbill)
			if ballance >= waterbill {
				remain2 := ballance - waterbill
				fmt.Println("Your balance is :", remain2)
			} else {
				fmt.Println("not enough money")
			}
		case 3:
			var gasbill float64
			fmt.Println("How much is your bill ?")
			fmt.Scan(&gasbill)
			if ballance >= gasbill {
				remain3 := ballance - gasbill
				fmt.Println("Your balance is :", remain3)
			} else {
				fmt.Println("not enough money")
			}

		}
	}
}
