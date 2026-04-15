package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	fmt.Println("SQLTerm - SQLite Terminal")
	fmt.Println("==========================")
	
	if len(os.Args) > 1 {
		dbFile := os.Args[1]
		var err error
		db, err = sql.Open("sqlite3", dbFile)
		if err != nil {
			fmt.Printf("❌ Open error: %v\n", err)
			os.Exit(1)
		}
		defer db.Close()
		fmt.Printf("📂 Opened: %s\n", dbFile)
	}
	
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nSQLTerm> ")
	
	for scanner.Scan() {
		query := strings.TrimSpace(scanner.Text())
		if query == "exit" || query == "quit" {
			break
		}
		if query == "" {
			fmt.Print("SQLTerm> ")
			continue
		}
		execQuery(query)
		fmt.Print("SQLTerm> ")
	}
}

func execQuery(query string) {
	query = strings.TrimSuffix(query, ";")
	
	if strings.HasPrefix(strings.ToUpper(query), "SELECT") {
		rows, err := db.Query(query)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			return
		}
		defer rows.Close()
		
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]interface{}, len(cols))
			for i := range vals {
				var s sql.NullString
				vals[i] = &s
			}
			rows.Scan(vals...)
			for _, v := range vals {
				fmt.Printf("%v\t", v)
			}
			fmt.Println()
		}
	} else {
		result, err := db.Exec(query)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			return
		}
		affected, _ := result.RowsAffected()
		fmt.Printf("✅ %d rows affected\n", affected)
	}
}
