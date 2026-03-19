# Mythic Agent Development — Project Rules

## OVERVIEW: What this project provides

This project provides a framework for LLM agents to build Mythic agents. This framework enforces guidelines to help ensure speedy development and high quality. The framework includes:

## PRE-REQUISITES: What you need to have set up before starting development

1. You should have access to the Mythic-Agent-Development skill, which provides reference implementations and documentation for developing Mythic agents. This is your primary resource for understanding how to implement your agent's Mythic profile and API interactions.
2. You should have a local development environment set up that can build the agent for the local OS/arch. This includes any necessary compilers, build tools, and dependencies required to compile the agent.

## MANDATORY GUIDELINES: Rules that you must follow when developing your agent

1. **Seperate agent business logic from OS specific calls**: Your agent's core logic should be decoupled from the specifics of how it interacts with the operating system. This allows for testing of components without needing access to complete a full OS environment, and makes it easier to adapt your agent to different platforms in the future.
2. **Tooling Usage**: You MUST use the provided testing scripts and mock C2 server for testing your agent. This ensures that your agent is tested in a consistent environment and that you are following best practices for testing.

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
6. During each modification to the codebase, you MUST run the appropriate tier of tests to validate that your changes do not introduce any regressions or issues. This is critical for maintaining the stability and reliability of your agent throughout development.
7. At the end of development, the following MUST be provided:
    - A AGENTS.md file that documents the agent's features, capabilities, and any known limitations. This should be written in a way that is clear and understandable for other Agents to read and understand.
    - A HUMANDS.md file that documents the agent's features, capabilities, and any known limitations in a way that is clear and understandable for human operators. This should be developer focused and include instructions for how to build, maintain, deploy, and use the agent effectively.
    - A INSTALL.md file that provides step-by-step instructions for how to build, deploy, and use the agent with Mythic. This should be written in a way that is clear and understandable for human operators, and should include any necessary prerequisites or dependencies.
    - A clean codebase with clear documentation and comments. The code should be organized in a way that is easy to navigate and understand, and should follow best practices for coding style and organization. Anything that is not directly related to the agent's functionality (e.g. build scripts, test scripts, etc.) should be clearly separated from the main codebase. Anything not required should be removed to keep the codebase clean and maintainable.

## Deployment Guidelines: Best practices for deploying your agent during Tier 2 and Tier 3 testing

1. Deployment of the agent to the Mythic server MUST follow recommended best practice as outlined in the mythic-implant-development skill. Access to a Mythic Server is provided with credentials found in the testing-scripts/testing-config.json file.
2. During Tier 2 and Tier 3, the labkit tool should be used to launch debug builds of the agent in target OS environments. This allows for easy access to agent logs and debugging information, which can be invaluable for troubleshooting issues during testing.
2. SSH access to the Mythic server is only to be used for deployment of the agent during Tier 2 and Tier 3 testing. All interactions with the Mythic server for testing purposes MUST be done through the Mythic API, using the CLI tool provided in testing-scripts/mythic_cli/cli.py. This ensures that all interactions are consistent and can be easily automated as part of the testing pipeline.

## Tiered Testing Pipeline

This project enforces a tiered testing pipeline. This is designed to speed up development, by allowing quick testing of individual components, before moving on to more complex integration testing. The tiers are:

### Tier 1 — Fast Local Validation (must complete in <30 seconds)

**What you MUST do when running Tier 1 validation**
- Ensure your local build environment is set up and can compile the agent for the local OS/arch.
- Ensure you have the Mythic mock C2 server available for protocol-level testing.
- Build the agent locally for the local OS/arch so that you can run unit tests and protocol tests.
- Run all unit tests (agent logic, crypto, serialization, config parsing etc.)
- Run protocol-level tests against the Mythic mock C2 server
- Lint and check for target-OS-specific build issues
- Verify that the agent can perform a check-in and key exchange with the mock C2 server, and that it can handle basic tasking.
- Tests MUST use the logic and components of the agent. It is acceptable to write small harnesses to facilitate invoking specific functionality under test, but you MUST NEVER write tests that are not invoking the agent's actual code. For example, you should not write a test that simulates the key exchange process without invoking the agent's key exchange code.

**Pass criteria:** All tests pass, all target binaries compile successfully, all protocol interactions with the mock C2 server succeed.

**On failure:** Fix the code. Do not attempt Tier 2. Re-run Tier 1 until clean.

### Tier 2 — Remote Validation Against Mythic (must complete in <5 minutes)

**What you MUST do when running Tier 2 validation**
- Upload a debug build of the agent to the Mythic server
- Ensure that the debug build contains verbose logging and additional logging to help with troubleshooting any issues that arise during testing. This will make it easier to identify and fix any problems that are encountered.
- Deploy the compiled agent to a single target OS using labkit
- Verifies: checkin succeeds, key exchange completes, basic tasking round-trip works (e.g. "whoami" task returns expected output).

**Pass criteria:** Agent checks in to Mythic server, receives a task, and returns a result.

**On failure:** Check debug logs, C2 logs and agent output. Fix and re-run FROM TIER 1 (since your code changed). Then re-attempt Tier 2.

### Tier 3 — Full End-to-End with Mythic (run only when Tiers 1+2 pass)

**What it does:**
- Upload a release build of the agent to the Mythic server
- Installs the agent's Mythic profile
- Generates a payload via the Mythic API
- Deploys to target OS using labkit
- Verifies callback appears in Mythic, all tasks execute, output is returned

**Pass criteria:** Callback visible in Mythic, all smoke-test tasks return
expected output.

**On failure:** Examine Mythic container logs, agent logs, and network captures.
Fix and re-run from Tier 1.

## Workflow Rules

1. When I describe what the agent should do, clarify requirements BEFORE writing
   code. Ask about: target OS, language, transport type, required task types, evasion needs, 
   and any other relevant details. Do not write code until requirements are clear.

2. Write code incrementally. After each meaningful change to the agent, run the test pipeline.

3. If you are unsure whether a change could affect protocol behavior, run from
   Tier 1. If you only changed a comment or docs, you may skip testing.

4. After Tier 3 passes, summarize what was built, what was tested, and any
   known limitations.

5. NEVER consider your task as complete unless Tier 3 has passed. All tiers must be completed successfully before you summarize your work as done.

6. Once the plan is created and you have been given permission to proceed, you must NEVER prompt the user until all tiers have been completed and passed. The only exception to this is if you encounter an issue that you cannot resolve on your own. Examples would be connectivity issues to the Mythic server or connectivity issues to the test servers.

# Additional Instructions

 - Using the mock C2 server: @./MOCK_SERVER.md
 - Using the labkit toolkit: @./LABKIT.md
 - Using the mythicd toolkit: @./MYTHICD.md
 - Using the mythic-cli tool:@./MYTHIC_CLI.md