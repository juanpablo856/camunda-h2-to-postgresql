package main

import (
	"bufio"
	"log"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const (
	defaultOutputFile = "camunda-postgres.sql"
	bufferSize        = 1000
)

// Result struct holds the processed chunk and its index to maintain order
type Result struct {
	index   int
	content string
}

func main() {
	// Get input and output file paths from command-line arguments
	inputFile, outputFile := parseFlags()

	// Read the input H2 SQL file
	// Open the input SQL file
	inFile, err := os.Open(inputFile)
	if err != nil {
		log.Fatalf("Error opening input file: %v", err)
	}
	defer inFile.Close()

	// Create the output SQL file
	outFile, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	// Process the file in statement-based chunks using parallel processing
	processedSQLChunks := processFileInParallel(inFile)

	// Write the processed chunks to the output file in order
	for i := 0; i < len(processedSQLChunks); i++ {
		if processedSQLChunks[i].content != "" {
			_, err := writer.WriteString(processedSQLChunks[i].content + "\n")

			if err != nil {
				log.Fatalf("Error writing to output file: %v", err)
			}
		}
	}

	log.Printf("SQL file %s successfully converted. \n", outputFile)
}

// parseFlags
func parseFlags() (string, string) {
	if len(os.Args) < 2 {
		log.Fatal("Usage: camundaH2ToPostgres --input <inputFile> [--output <outputFile>]")
	}

	inputFile := ""
	outputFile := defaultOutputFile

	for i, arg := range os.Args {
		if arg == "--input" || arg == "-i" {
			if i+1 < len(os.Args) {
				inputFile = os.Args[i+1]
			} else {
				log.Fatal("No input file provided after --input flag")
			}
		} else if arg == "--output" || arg == "-o" {
			if i+1 < len(os.Args) {
				outputFile = os.Args[i+1]
			} else {
				log.Fatal("No output file provided after --output flag")
			}
		}
	}

	if inputFile == "" {
		log.Fatal("Input file is required")
	}

	return inputFile, outputFile
}

// processFileInParallel processes the file statement-by-statement using parallel goroutines, ensuring the order is maintained.
func processFileInParallel(inFile *os.File) []Result {
	var wg sync.WaitGroup
	resultChan := make(chan Result, bufferSize) // Buffer size can be adjusted as needed

	// Use a slice to collect results in order
	var results []Result

	scanner := bufio.NewScanner(inFile)
	var statementBuffer []string
	chunkIndex := 0

	// For each line in the file, accumulate lines until a full SQL statement is detected
	for scanner.Scan() {
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)

		// Trim and add the current line to the buffer
		statementBuffer = append(statementBuffer, trimmedLine)

		// If the current line ends with a semicolon, treat it as the end of the SQL statement
		if strings.HasSuffix(trimmedLine, ";") {
			wg.Add(1)

			// Process the accumulated statement in a separate goroutine
			go func(index int, statement []string) {
				defer wg.Done()
				processedStatement := processSQLChunk(statement)
				resultChan <- Result{index: index, content: processedStatement}
			}(chunkIndex, statementBuffer)

			// Reset the buffer and increment the chunk index
			statementBuffer = []string{}
			chunkIndex++
		}
	}

	// Handle any remaining SQL statements in the buffer
	if len(statementBuffer) > 0 {
		wg.Add(1)
		go func(index int, statement []string) {
			defer wg.Done()
			processedStatement := processSQLChunk(statement)
			resultChan <- Result{index: index, content: processedStatement}
		}(chunkIndex, statementBuffer)
	}

	// Close the channel when all goroutines are done
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect the results from the channel
	for result := range resultChan {
		results = append(results, result)
	}

	// Sort results by index to maintain the original order
	sort.Slice(results, func(i, j int) bool {
		return results[i].index < results[j].index
	})

	return results
}

// processSQLChunk applies the SQL transformations to a chunk of lines (a full SQL statement)
func processSQLChunk(chunk []string) string {
	var statement = strings.Join(chunk, "\n")

	// transformation functions
	transformations := []func(string) string{
		removeCreateTableStatements,
		removeAlterTableStatements,
		removeCreateIndexStatements,
		removeDropAliasStatements,
		removePublicSchemaPrefix, // must run before removeDoubleQuotes, which strips the quotes it matches on
		removeDoubleQuotes,
		convertHexStrings,
		replaceCreateTempTable,
		replaceBinaryLargeObject,
		replaceDropTableIfExists,
		commentOutCreateUser,
		commentOutCreateAlias,
		replaceVarbinary,
	}

	// Apply each transformation in sequence
	for _, transform := range transformations {
		statement = transform(statement)
	}

	return statement
}

// Regex-based functions to remove specific SQL statements
func removeCreateTableStatements(sql string) string {
	re := regexp.MustCompile(`(?i)CREATE\s+(CACHED\s+|LOCAL\s+TEMPORARY\s+|TEMP\s+)?TABLE\s+("[^"]+"\.)?"[^"]+"\s*\([^;]+\);?`)
	return re.ReplaceAllString(sql, "")
}

func removeAlterTableStatements(sql string) string {
	re := regexp.MustCompile(`(?i)ALTER\s+TABLE\s+(?:"[^"]+"(?:\."[^"]+")*|\w+)\s+[^;]+;?`)
	return re.ReplaceAllString(sql, "")
}

func removeCreateIndexStatements(sql string) string {
	re := regexp.MustCompile(`(?i)CREATE\s+INDEX\s+(?:"[^"]+"(?:\."[^"]+")*|\w+)\s+[^;]+;?`)
	return re.ReplaceAllString(sql, "")
}

func removeDropAliasStatements(sql string) string {
	re := regexp.MustCompile(`(?i)DROP\s+ALIAS\s+IF\s+EXISTS\s+[^;]+;?`)
	return re.ReplaceAllString(sql, "")
}

func convertHexStrings(sql string) string {
	// Convert hex literals (e.g., X'...') to PostgreSQL format (E'\\x...')
	re := regexp.MustCompile(`X'([0-9A-Fa-f]+)'`)
	return re.ReplaceAllString(sql, "E'\\\\x$1'")
}

// removeDoubleQuotes drops identifier quotes ("ACT_X") but keeps double quotes
// inside '...' string literals, which are data (e.g. JSON variables).
// An escaped quote (two single quotes) toggles twice, so it stays inside the literal.
func removeDoubleQuotes(sql string) string {
	var b strings.Builder
	b.Grow(len(sql))
	inString := false
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if c == '\'' {
			inString = !inString
		}
		if c == '"' && !inString {
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// Individual transformation functions
func replaceCreateTempTable(sql string) string {
	return strings.ReplaceAll(sql, "CREATE CACHED LOCAL TEMPORARY TABLE IF NOT EXISTS", "CREATE TEMPORARY TABLE")
}

func replaceBinaryLargeObject(sql string) string {
	return strings.ReplaceAll(sql, "BINARY LARGE OBJECT", "BYTEA")
}

func replaceDropTableIfExists(sql string) string {
	return strings.ReplaceAll(sql, "DROP TABLE IF EXISTS", "DROP TABLE")
}

func commentOutCreateUser(sql string) string {
	return strings.ReplaceAll(sql, "CREATE USER IF NOT EXISTS", "-- CREATE USER")
}

func commentOutCreateAlias(sql string) string {
	return strings.ReplaceAll(sql, "CREATE ALIAS", "-- CREATE ALIAS")
}

func removePublicSchemaPrefix(sql string) string {
	return strings.ReplaceAll(sql, `"PUBLIC".`, "")
}

func replaceVarbinary(sql string) string {
	return strings.ReplaceAll(sql, "VARBINARY", "BYTEA")
}
