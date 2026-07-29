# Spec: Keyword Sheet

## ADDED Requirements

### Requirement: R1 - Keyword data model

The system SHALL provide a `Keyword` data structure that maps a programming concept to:
- A set of AST pattern signatures (lens keys)
- A vocabulary of designer-friendly terms
- A reading with Direction (Better/Worse/Neutral)
- Optional references to literature

#### Scenario: Keyword struct exists

Given a programming concept
When a Keyword data structure is defined
Then it SHALL map the concept to pattern signatures, vocabulary, reading, and references

### Requirement: R2 - Pattern matching

The system SHALL match keyword patterns against lens profiles to identify which concepts are present in a given file or project.

#### Scenario: Match against lens profile

Given a lens profile for a Go file
When pattern matching runs
Then it SHALL identify which keyword concepts are present

### Requirement: R3 - TUI rendering

The system SHALL render keyword sheets in the TUI showing:
- The concept name
- The vocabulary (designer-friendly terms)
- The reading (what it means for code quality)
- The direction annotation

#### Scenario: Basic keyword detection

Given a Go file with error handling patterns
When the user selects the file in the TUI
Then the keyword sheet SHALL show "Error Handling" concept with direction

#### Scenario: Empty profile

Given a file with no recognizable patterns
When the user selects the file
Then the keyword sheet SHALL show "No patterns detected" or similar empty state

### Requirement: R4 - Direction context

The system SHALL provide Direction annotations that are contextualized by project type, never absolute verdicts.

#### Scenario: Direction is not a verdict

Given a keyword sheet for "Error Handling"
When the reading says "Direction: Worse"
Then the output SHALL explain this is relative to production code standards, not an absolute judgment
