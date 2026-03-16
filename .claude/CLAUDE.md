# Mythic Agent Development — Project Rules

## OVERVIEW: What this project provides

This project provides a framework for LLM agents to build Mythic agents. This framework enforces guidelines to help ensure speedy development and high quality. The framework includes:

## MANDATORY GUIDELINES: Rules that you must follow when developing your agent

1. **Seperate agent business logic from OS specific calls**: Your agent's core logic should be decoupled from the specifics of how it interacts with the operating system. This allows for testing of components without needing access to complete a full OS environment, and makes it easier to adapt your agent to different platforms in the future.

## Development Guidelines: Best practices to follow for efficient development

1. Establish a robust development environment. This MUST include:
    - A local build environment capable of building the agent for the local OS/arch.
    - A cross-compilation setup for building the agent for all target OS/arch combinations (if possible).
    - Build scripts that automate the compilation process and ensure consistent builds.
    - A gitignore file that excludes build artifacts, logs, and other non-source files from version control.
2. Setup this repository for Mythic agent development. This MUST include:
    - A config.json file
    - A agent_capabilities.json file
3. Use the Mythic skill provided as a source of reference for how to implement the agent's Mythic profile and API interactions.
4. A plan for developing the agent should be established before writing code. This plan should include:
    - A clear definition of the agent's capabilities and features. If any ambiguities exist, they should be clarified before development begins.
    - A breakdown of the development tasks required to implement those features.
5. Follow the tiered testing pipeline outlined below to ensure that your agent is thoroughly tested at each stage of development. This will help catch issues early and speed up the development process.
6. At the end of development, the following MUST be provided:
    - A AGENTS.md file that documents the agent's features, capabilities, and any known limitations. This should be written in a way that is clear and understandable for other Agents to read and understand.
    - A HUMANDS.md file that documents the agent's features, capabilities, and any known limitations in a way that is clear and understandable for human operators. This should be developer focused and include instructions for how to build, maintain, deploy, and use the agent effectively.
    - A INSTALL.md file that provides step-by-step instructions for how to build, deploy, and use the agent with Mythic. This should be written in a way that is clear and understandable for human operators, and should include any necessary prerequisites or dependencies.
    - A clean codebase with clear documentation and comments. The code should be organized in a way that is easy to navigate and understand, and should follow best practices for coding style and organization. Anything that is not directly related to the agent's functionality (e.g. build scripts, test scripts, etc.) should be clearly separated from the main codebase. Anything not required should be removed to keep the codebase clean and maintainable.

## Tiered Testing Pipeline

This project enforces a tiered testing pipeline. This is designed to speed up development, by allowing quick testing of individual components, before moving on to more complex integration testing. The tiers are:

### Tier 1 — Fast Local Validation (must complete in <30 seconds)

**What you MUST do when running Tier 1 validation**
- Ensure your local build environment is set up and can compile the agent for the local OS/arch.
- Ensure you have the mock C2 harness available for protocol-level testing.
- Build the agent locally for the local OS/arch so that you can run unit tests and protocol tests.
- Run all unit tests (agent logic, crypto, serialization, config parsing)
- Run protocol-level tests against the mock C2 harness
- Lints and checks for target-OS-specific build issues

**Pass criteria:** All tests pass, all target binaries compile successfully.

**On failure:** Fix the code. Do not attempt Tier 2. Re-run Tier 1 until clean.

### Tier 2 — Container Integration (must complete in <2 minutes)

**What it does:**
- Starts the mock C2 server in a container
- Deploys the compiled agent to a Linux target container
- Verifies: checkin succeeds, key exchange completes, basic tasking round-trip works
- Captures agent stdout/stderr and C2 logs for analysis

**Pass criteria:** Agent checks in, receives a task, and returns a result.

**On failure:** Check C2 logs and agent output. Fix and re-run FROM TIER 1
(since your code changed). Then re-attempt Tier 2.

### Tier 3 — Full End-to-End with Mythic (run only when Tiers 1+2 pass)

**What it does:**
- Brings up a full Mythic instance via docker-compose
- Installs the agent's Mythic profile
- Generates a payload via the Mythic API
- Deploys to target OS containers/VMs (per TARGET_OS in project config)
- Verifies callback appears in Mythic, tasks execute, output is returned
- Tears down the environment

**Pass criteria:** Callback visible in Mythic, all smoke-test tasks return
expected output.

**On failure:** Examine Mythic container logs, agent logs, and network captures.
Fix and re-run from Tier 1.

## Workflow Rules

1. When I describe what the agent should do, clarify requirements BEFORE writing
   code. Ask about: target OS, transport type, required task types, evasion needs.

2. Write code incrementally. After each meaningful change, run the test pipeline.

3. If you are unsure whether a change could affect protocol behavior, run from
   Tier 1. If you only changed a comment or docs, you may skip testing.

4. After Tier 3 passes, summarize what was built, what was tested, and any
   known limitations.

5. NEVER mark a task as complete unless Tier 3 has passed (or Tier 3 is
   explicitly out of scope for the current task).

# Additional Instructions

 - Using the mock C2 server:@./MOCK_SERVER.md