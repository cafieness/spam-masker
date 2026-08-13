# Spam Masker

Concurrent CLI application that detects and masks HTTP links

In this project I practiced concepts such as **goroutines, channels, worker pools, context cancellation, interfaces, logging, testing, and CI/CD**

## How It Works

The application reads lines from an input file and distributes them between multiple workers

```text
Input File
    │
    ▼
Producer
    │
    ▼
Jobs Channel
    │
 ┌──┼──┐
 ▼  ▼  ▼
 W1 W2 W3  ← Goroutines
 │  │  │
 └──┼──┘
    ▼
Results Channel
    │
    ▼
Presenter
    │
    ▼
Output File
```

The worker pool is limited to **10 concurrent workers** to avoid creating an unbounded number of goroutines

## Example

**Input File:**

```text
Visit http://example.com for more information.
```

**Output File:**

```text
Visit http://*********** for more information.
```

## Usage

Clone the repository:

```bash
git clone https://github.com/cafieness/spam-masker.git
cd spam-masker
```

Run the application:

```bash
go run . --input example.txt
```

You can also specify output file and log level:

```bash
go run . --input example.txt --output masked.txt --level info
```


## Development

Run tests:

```bash
make test
```

Run linter:

```bash
make lint
```

Run all checks (tests and linter):

```bash
make check
```