# lms-validators

Validation services for [LMS](https://github.com/devolaie/lms-hub). Each service receives a student's solution together with the instructor's test cases over gRPC, runs the solution and returns a report that the server stores with the submission.

> Part of LMS. See [lms-hub](https://github.com/devolaie/lms-hub) for an overview of the whole system.

| Service | Validates |
| --- | --- |
| `service-cpu` | Assembly programs for a simplified Intel 8080 |
| `service-mt` | Turing machines |
| `service-template` | A minimal starting point for a new validator |

## Building
Requires Go (versions listed in `go.mod`).

```shell
go test ./...
go build -o bin/ ./...
```

Every service is built into `bin/`, named after its folder.

## Usage

### Running
```shell
bin/service-cpu -port <port> -token <token>
```

| Flag | Environment variable | Default | Description |
| --- | --- | --- | --- |
| `-port` | `PORT` | `50051` | Port to listen on |
| `-token` | `VALIDATOR_TOKEN` | *(required)* | Token the server must send in the `authorization` header |

The service stops gracefully on Ctrl+C, letting running validators finish.

### Making it available on the platform
To make it available on the platform, register it in the server's admin shell with the same token.
```shell
grpc connection add --service <service_name> --address <ip_address> --port <port> --key <token>
```
Multiple instances can be registered for one service. The server sends each request to the least busy one.

## Project structure
### Shared between services
| Folder | Description |
| --- | --- |
| proto/ | service.proto and generated Go code |
| validator/ | gRPC server: flags, token check, graceful shutdown |


### Validators
| Folder | Description |
| --- | --- |
| service-cpu/sim/ | assembler, CPU, comparison of results and test runner |
| service-mt/sim/ | Turing Machine and test runner |
| service-template/ | minimal validator |

Every service in its `main` passes one function to the shared server:
```go
func main(){
    validator.Serve(sim.Run)
}
```

## Contract
The server calls a single method defined in [`proto/service.proto`](proto/service.proto):
```proto
service Service {
  rpc ServiceFunction (ServiceRequest) returns (ServiceReply) {}
}
```
The request message is `<submission>|<test cases JSON>`. The reply is the report text a student will see. If the input cannot be processed, the reply is `err` and the reason is written to the validator's log. This should rarely happen for frontend modules as data should be sent pre-validated.

After changing the `.proto` file, regenerate the Go code with:
```shell
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/service.proto
```
The server keeps an identical copy of `.proto` file and respective generated Java code.

## CPU validator
Student submission is assembly source:
- one instruction per line
- case-insensitive
- `;` starts a comment

```asm
MVI A, 0x10   ; load 16 into A
ADD B
HLT
```

The program is loaded into memory from address `0x0000` and runs until `HLT` or at most 1000 steps.

### Supported instructions
| Instruction | Opcode | Flags |
| --- | --- | --- |
| `MOV A,B` `MOV B,A` `MOV A,C` `MOV C,A` | `78` `47` `79` `4F` | none |
| `MVI A,n` `MVI B,n` `MVI C,n` | `3E` `06` `0E` | none |
| `ADD B` `ADD C` | `80` `81` | Z, S, P, CY, AC |
| `SUB B` `SUB C` | `90` `91` | Z, S, P, CY, AC |
| `INR A` | `3C` | Z, S, P, AC |
| `DCR A` | `3D` | Z, S, P, AC |
| `HLT` | `76` | none |

Flags resemble the Intel 8080, where:
- `CY` - carry or borrow
- `P` - even parity
- `AC` - carry out of bit 3

> The simulator was built to demonstrate the platform, so the instruction set is small.
> Adding an instruction is on entry in the table in [`instructions.go`](service-cpu/sim/instructions.go)
>```go
>add("D", 0x82),
>```
> Instructions with new behaviour need a constructor next to `add`, `mov` and others.
> A test case in `TestExecute_Instructions` should also be added.

### Test cases
```json
[
  {
    "input":  { "registers": { "B": 5 } },
    "output": { "accumulator": { "A": 21 }, "flags": { "Z": 0, "CY": 0 } }
  }
]
```
Inputs and outputs may contain `registers` (B, C, D, E, H, L, SP, PC), `accumulator` (A), `flags` (Z, S, P, CY, AC) and `memory`. 
- Anything not listed in `input` starts as 0. The program is loaded over the starting memory, so instructor-provided memory survives everywhere except for program section.
- Only values listed in `output` are checked. Anything not listed can hold any value, so a solution may use spare registers or memory freely.

Memory addresses can be written in decimal or hex values:
```json
{
  "16": 1,
  "0x44": 22
}
```

### Report
Each test case returns a percentage of checked values that matched. The overall score is the average.

```
Validation Result:
===================
Overall Score: 50/100
Tests Passed: 1/2
Status: 1/2 tests passed
 
Test 1: PASSED (100/100)
 
Test 2: FAILED (0/100)
  Accumulator A: expected 0x15 (21), got 0x14 (20)
```

## Turing Machine validator
Student submission is a machine exported by the simulator module:
```json
{
  "allowedSymbols": "1",
  "numStates": 2,
  "startFromLeft": true,
  "transitionTable": {
    "1": { "q0": { "type": "work", "state": 0, "write": "1", "dir": "R" }, "q1": { "type": "HLT" } },
    "#": { "q0": { "type": "work", "state": 1, "write": "1", "dir": "-" }, "q1": { "type": "HLT" } }
  }
}
```

- `allowedSymbols` - symbol is a single character. Blank `#` is always allowed.
- `transitionTable[symbol][state]` - indexed by the symbol under the head, then the state. Every pair must be defined.
- Cell types:
  - `work` - writes `write` at head position, moves in direction `dir` and switches to `state`
  - `HLT` - stops the machine in success state
  - `ERR` - stops the machine in fail state

The tape has 99 cells. The head starts in the middle on either the first or last input symbol defined by `startFromLeft`. Each test case has a step limit of 100,000.

### Test cases
```json
[{ "input": "11", "output": "111" }]
```
A test passes when a machine reaches `HLT` and the tape (with blanks trimmed from both ends) equals `output`.

### Report
```json
{
  "totalTests": 1,
  "passedTests": 1,
  "failedTests": 0,
  "results": [
    {
      "testNumber": 1,
      "input": "11",
      "expected": "111",
      "actualOutput": "111",
      "passed": true,
      "message": "Correct! Completed in 3 steps",
      "steps": 3,
      "halted": true,
      "error": false
    }
  ]
}
```

## Writing a new validator
1. Copy `service-template` to a new folder (e.g. `service-python`)
2. Replace `check` with a real validation logic. The template splits the input and parses test cases, but `testCase` type has to be adjusted to match the format.
3. `go build -o bin/ ./...` builds as `bin/service-python`
4. Run it with a token and register in the server's admin shell.

> Validators do not have to be written in Go. Any language with gRPC support works, as long as it implements `proto/service.proto` and checks the `authorization` header.

## Testing
```shell
# for all packages
go test ./...

# for one package with all tests listed
go test ./service-cpu/sim/ -v
```

## Known issues

### CPU validator
- [x] The assembler accepts anything starting with a known mnemonic - `ADD BX` was translated to `ADD B`
- [x] Certain instructions (`MOV A, B`) do not accept spaces after commas
- [x] `INR` / `DCR` change flags incorrectly
- [x] Test-case starting memory overwrites loaded program instead of the other way around
- [x] Expected memory cells with explicitly listed 0 are skipped
- [x] Mismatch details are built, but never included in the report
- [x] The auth token is a hard-coded string
- [ ] Current flag handling is different from un-updated frontend module, which can cause output mismatches

### Turing Machine validator
- [x] When starting from the right, validator places the input differently from the simulator, so the machine can fail from running out of tape bounds
- [x] Empty or multi-character `write` symbols are allowed
- [x] Unknown cell types are interpreted as `work` cells
- [x] Too long inputs are silently truncated.
- [x] Some validation errors are being discarded
- [ ] Frontend module allows users to move the starting cell, but currently it is not sent as a part of submission

### Other
- [x] Template validator implements a different (sample) version of gRPC contract
- [ ] Requests are split at the first `|`, so a submission containing `|` may be misparsed
- [ ] Validation errors are returned to server as `err` only. The reason is only in validator's log.
- [ ] Both validators report in different formats:
  - CPU - plain text
  - Turing machine - JSON

## Planned improvements
- **Structured request format** - splitting submission and test cases into separate fields removes the parsing issue mentioned above.
- **Shared report format** - this together with update to main frontend app will allow for consistent results display.
- **gRPC reflection** - added behind a flag, so tools used for testing (like Postman) can discover the service without the `.proto` file.
- **Dockerfiles** for each service
- **Expanded 8080 instruction set**

## Built with
- [Go](https://go.dev/)
- [gRPC](https://grpc.io/)
