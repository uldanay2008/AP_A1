# AP1 Assignment 1 – Go Basics

**Student:** Bazarbay Uldanay  
**Group:** SE-2512  
**Course:** Advanced Programming 1

## Project Description

This project demonstrates basic Go programming concepts through four exercises:

1. **Library Management** – managing books, borrowing and returning books.
2. **Shapes** – calculating the area and perimeter of different geometric shapes using interfaces.
3. **Company Management** – managing full-time and part-time employees using interfaces.
4. **Bank Account** – depositing money, withdrawing money, checking balance and viewing transaction history.

## Project Structure

```text
awesomeProject/
├── main.go
├── go.mod
├── library/
│   └── library.go
├── shapes/
│   └── shapes.go
├── company/
│   └── company.go
├── bank/
│   └── bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Requirements

- Go 1.27 or compatible Go version.
- GoLand or another Go IDE.

## How to Run

1. Open the project in GoLand.
2. Open the terminal in the project root directory.
3. Run the following command:

```bash
go run .
```

4. Select an option from the main menu.

To check the code, run:

```bash
go vet ./...
```

## Main Menu

The program provides the following options:

```text
=== MAIN MENU ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

## Exercise 1 – Library Management

The Library package allows users to:

- Add new books.
- Borrow books.
- Return books.
- List available books.
- Handle errors such as duplicate book IDs and missing books.

**Sample session:**

```text
=== Library Menu ===
1. Add Book
2. Borrow Book
3. Return Book
4. List Available Books
0. Back
```

## Exercise 2 – Shapes

The Shapes package uses the Shape interface with Area() and Perimeter() methods.

It supports:
- Rectangle
- Circle
- Square
- Triangle

**Sample output:**

```text
shapes.Rectangle: Area = 12.00, Perimeter = 14.00
shapes.Circle: Area = 78.54, Perimeter = 31.42
shapes.Square: Area = 16.00, Perimeter = 16.00
shapes.Triangle: Area = 6.00, Perimeter = 12.00
```

## Exercise 3 – Company Management

The Company package uses the Employee interface.

It supports:
- FullTimeEmployee
- PartTimeEmployee
- Adding employees.
- Listing employees.
- Checking duplicate employee IDs.

**Sample session:**

```text
=== Company Employees ===
ID: 1 | Full-time Employee: ID=1, Name=Uldanay, Salary=300000.00
ID: 2 | Part-time Employee: ID=2, Name=Aruzhan, Hourly Rate=2000.00, Hours Worked=40.00
```

## Exercise 4 – Bank Account

The Bank package supports:

- Depositing money.
- Withdrawing money.
- Checking account balance.
- Viewing transaction history.
- Rejecting zero or negative deposits.
- Rejecting withdrawals greater than the available balance.

**Sample session:**

```text
=== Bank Menu ===
1. Deposit
2. Withdraw
3. Show Balance
4. Transaction History
0. Back
```

## Conclusion

This project helped me practice Go fundamentals, including:

- Structs and methods.
- Interfaces.
- Maps and slices.
- Pointers.
- Error handling.
- Packages and imports.
- Loops and switch statements.
- Basic object-oriented programming concepts in Go.
