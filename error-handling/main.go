package main

import (
	"errors"
	"fmt"
)

// TODO 1: Define sentinel errors ErrInvalidAmount and ErrInsufficientFunds using errors.New.
var ErrInvalidAmount = errors.New("amount must be greater than zero");
var ErrInsufficientFunds = errors.New("insufficient funds");

// TODO 2: Define custom error struct LimitError (Amount, MaxLimit) implementing Error() string.
type LimitError struct {
	Amount int;
	MaxLimit int;
}

func (e *LimitError) Error() string{
	return fmt.Sprintf(
		"withdrawal amount %d exceeds daily limit of %d",
		e.Amount,
		e.MaxLimit,
	)
}

// TODO 3: Implement Withdraw(balance, amount, dailyLimit int) (int, error)
// returning wrapped sentinel errors (%w) or *LimitError.

func Withdraw(balance,amount,dailyLimit int) (int,error) {
	if amount<=0{
		return 0,fmt.Errorf("withdraw: %w",ErrInvalidAmount);
	}

	if amount>dailyLimit{
		return 0,&LimitError{
			Amount:amount,
			MaxLimit:dailyLimit,
		}
	}

	if amount>balance{
		return 0,fmt.Errorf(
			"withdraw %d from %d : %w",
			amount,
			balance,
			ErrInsufficientFunds,
		)
	}

	return balance - amount,nil
}




func main() {

	// TODO 4: Test valid, invalid, over-limit, and insufficient-funds withdrawals,
	// inspecting failures with errors.Is and errors.As.

	balance := 500
	dailyLimit:=1000

	tests:= []struct{
		name string;
		amount int;
	}{
		{"Valid withdrawal", 200},
		{"Invalid amount", -50},
		{"Over daily limit", 1500},
		{"Insufficient funds", 900},
	}

	for _,test := range tests{
		fmt.Println("\n---",test.name,"---");

		newBalance,err := Withdraw(
			balance,
			test.amount,
			dailyLimit,
		);

		if err!=nil{
			switch{
				case errors.Is(err,ErrInvalidAmount):
					fmt.Println("Error: Please enter an amount greater than zero.")
			
				case errors.Is(err, ErrInsufficientFunds):
					fmt.Println("Error: Insufficient account balance.")

				default:
					var limitErr *LimitError;

					if errors.As(err,&limitErr){
						fmt.Printf(
							"Error: Withdrawal of %d exceeds your daily limit of %d.\n",
							limitErr.Amount,
							limitErr.MaxLimit,
						)
					}else{
						fmt.Println("Unexpexted Error",err);
					}
				continue
			}	
		}
		fmt.Println("Withdrawal successful!")
		fmt.Println("Amount withdrawn:", test.amount)
		fmt.Println("Remaining balance:", newBalance)		
	} 
}


