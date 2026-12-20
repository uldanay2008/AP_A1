## Checkpoint – week 2 practice, 20.12.2026

uldanay, SE-2512. Reviewer: Moldir.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:35, 0 hint(s) – History lies.
- Change race: Hexagon – 2/3 tests in 2:10.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks – clearly describes that the function lists all available books.
- The least clear name, and why: RunCompany – the name does not clearly explain what the function does.

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                                                                                               |
| --- | --------------------------------------------------------------------------------- | ------- | -------------------------------------------------------------------------------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                                                                                                  |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                                                                                                  |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                                                                                                  |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                                                                                                  |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                                                                                                  |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                                                                                                  |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                                                                                                  |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | Problem | The same book can be added twice because the program does not check if the book ID already exists. |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                                                                                                  |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                                                                                                  |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                                                                                                  |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                                                                                                  |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                                                                                                  |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                                                                                                  |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                                                                                                  |
| C4  | AddEmployee refuses a duplicate ID                                                | OK      | –                                                                                                  |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                                                                                                  |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                                                                                                  |
| B2  | Deposit refuses 0 and negative amounts                                            | OK      | –                                                                                                  |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK      | –                                                                                                  |
| B4  | GetBalance() returns the balance                                                  | OK      | –                                                                                                  |
| B5  | Only successful operations go into the history                                    | OK      | –                                                                                                  |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                                                                                                  |

### Fix before Sunday 23:59

- [ ] L6 – The same book can be added twice because the program does not check if the book ID already exists. _(Official check by Moldir)_

### Ping-pong cards I answered

| Card           | Req. | Topic                 | Result | My prediction                                                                                 | Did what A1 asks |
| -------------- | ---- | --------------------- | ------ | --------------------------------------------------------------------------------------------- | ---------------- |
| Forget make    | L2   | Maps                  | ✓      | –                                                                                             | –                |
| Zero and minus | B2   | Errors and edge cases | ✓      | They will be rejected if amount <= 0 { return errors.New("deposit amount must be positive") } | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                 | Result |
| ------------------------------------------------------------------------------ | --------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                     | ✓      |
| The exact error message when you borrow a book that does not exist.            | book with ID X9 not found                                 | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit() Withdraw() GetBalance() GetTransactionHistory() | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | %T                                                        | ✓      |
| Key type and value type of the map in Company.                                 | map[]Employee                                             | ~      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

- Fixed L6 in the Library package.
- Added a duplicate ID check in `AddBook()`.
- Now the program returns an error if a book with the same ID already exists.
- Tested adding two books with the same ID. The second book was rejected.