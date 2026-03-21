# Mythic Agent Development — Project Rules

## OVERVIEW: What this project provides

This project provides a framework for LLM agents to build Mythic agents. This framework enforces guidelines to help ensure speedy development and high quality output. The framework includes:

## MANDATORY PRE-REQUISITES: What you need to have set up before starting development

1. You should have access to the Mythic-Agent-Development skill, which provides reference implementations and documentation for developing Mythic agents. This is your primary resource for understanding how to implement your agent's Mythic profile and API interactions.
2. You should have access to testing scripts contained within the testing-scripts directory. These scripts are designed to help you test your agent at various stages of development, and should be used as part of the tiered testing pipeline outlined below.
3. You should have access to credentials for running the testing scripts within the testing-scripts/testing-config.json file.
4. You will be executing from within a Docker container. You must check the local architecture of the container and local OS.
5. Your environment will have access to Docker, which you can use to deploy test tools. However you must consider the limitations of Docker in Docker, such as port forwarding.

## DEVELOPMENT

### MANDATORY GUIDELINES: Rules that you must follow when developing your agent

1. **Seperate agent business logic from OS specific calls**: Your agent's core logic should be decoupled from the specifics of how it interacts with the operating system. This allows for testing of components without needing access to complete a full OS environment, and makes it easier to adapt your agent to different platforms in the future.
2. **Tooling Usage**: You MUST always use the provided testing scripts for testing your agent during development.

### DEVELOPMENT BEST PRACTICE GUIDELINES: Best practices to follow for efficient development

1. Establish a robust and efficient development environment. This MUST include:
    - A local build environment capable of building the agent for the local OS/arch.
    - A cross-compilation setup for building the agent for all target OS/arch combinations.
    - Build scripts that automate the compilation process and ensure consistent builds each time.
2. Setup this repository for Mythic agent development. This MUST include:
    - A config.json file
    - A agent_capabilities.json file
    - A structured codebase inline with the Mythic skill reference implementations
3. Always use the Mythic skill provided as a source of reference for how to implement the agent's Mythic profile and API interactions.
4. A plan for developing the agent should be established before writing code. This plan should include:
    - A clear definition of the agent's capabilities and features. If any ambiguities exist, they should be clarified with the user before development begins.
    - A breakdown of the development tasks into a task list required to implement those features.
5. Follow the tiered testing pipeline outlined below to ensure that your agent is thoroughly tested at each stage of development. This will help catch issues early and speed up the development process.
6. After each modification to the codebase, you MUST run the appropriate tier of tests to validate that your changes do not introduce any regressions or issues. This is critical for maintaining the stability and reliability of your agent throughout development.
7. At the end of development, the following MUST be provided:
    - A AGENTS.md file that documents the agent's features, capabilities, and any known limitations. This should be written in a way that is clear and understandable for other Agents to read and understand.
    - A HUMANDS.md file that documents the agent's features, capabilities, and any known limitations in a way that is clear and understandable for human operators. This should be developer focused and include instructions for how to build, maintain, deploy, and use the agent effectively.
    - A INSTALL.md file that provides step-by-step instructions for how to build, deploy, and use the agent with Mythic. This should be written in a way that is clear and understandable for human operators, and should include any necessary prerequisites or dependencies.
    - A clean codebase with clear documentation and comments. The code should be organized in a way that is easy to navigate and understand, and should follow best practices for coding style and organization. Anything that is not directly related to the agent's functionality (e.g. build scripts, test scripts, etc.) should be clearly separated from the main codebase. Anything not required should be removed to keep the codebase clean and maintainable.

## DEPLOYMENT

### Deployment Tools: Tools provided to help with deploying your agent during testing

For deployment, several tools are made available to ensure that the focus is on code quality and not on deployment mechanics. These tools are:

- labkit - A tool used to deploy test agents to target OS environments. This tool provides a streamlined interface for deploying agents and allows for easy access to agent logs, debugging information, and the running status of the agent in the target environment.
- mythicd - A tool used to deploy Mythic containers for testing purposes. This tool provides a CLI interface for managing Mythic containers, including starting and stopping containers, viewing logs, and managing container resources.
- mythic-cli - A tool used to interact with the Mythic server API. This tool provides a CLI interface for performing various actions against the Mythic server, such as generating new payloads, logs from payload builds, executing tasking against an agent, and viewing tasking results.
- mock_mythic_server - A mock implementation of the Mythic C2 server that can be used for protocol-level testing during Tier 1. This allows you to test your agent's interactions with the Mythic server without needing to deploy to a full Mythic environment and is designed to increase development speed during the early stages of development.

### Deployment Guidelines: Best practices for deploying your agent during Tier 2 testing

1. Construction of the agent code and assets MUST follow recommended best practice as outlined in the mythic-implant-development skill. Access to tooling used to deploy test agents to the Mythic Server is provided along with credentials found in the testing-scripts/testing-config.json file.
2. During Tier 2 testing, the labkit tool should be used to launch debug builds of the agent in target OS environments. This allows for easy access to agent logs and debugging information, which can be invaluable for troubleshooting issues during testing.
3. All interactions with the Mythic server for testing purposes MUST be done through the Mythic tooling provided in testing-scripts. This ensures that all interactions are consistent and can be easily automated as part of the testing pipeline.

## TESTING

### MANDATORY TESTING GUIDELINES: Tiered Testing Pipeline

This project enforces a tiered testing pipeline. This is designed to speed up development by allowing quick testing of individual components, before moving on to more complex integration testing. The tiers are:

#### Tier 1 — Fast Local Validation (run as often as needed during development)

**What you MUST do when running Tier 1 validation**

- Ensure your local build environment is set up and can compile the agent for the local OS/arch.
- Ensure you have the Mock Mythic Server setup and available for protocol-level testing.
- Build the agent locally for the local OS/arch so that you can run unit tests and protocol tests.
- Run all unit tests (agent logic, crypto, serialization, config parsing etc.)
- Run all protocol-level tests against the Mock Mythic Server
- Lint and check for target-OS-specific build issues
- Verify that the agent can perform a check-in and key exchange with the Mock Mythic Server, and that it can handle basic tasking.

**What you MUST NEVER do when running Tier 1 validation**

- Your must never create tests that do not invoke the agent's actual code. For example, you should not write a test that simulates the key exchange process without invoking the agent's key exchange code. The purpose of Tier 1 is to validate that the actual code of the agent is functioning correctly, so all tests must be designed to invoke the agent's codebase directly.
- You must never skip Tier 1 testing and move directly to Tier 2 or Tier 3 testing. Tier 1 is a critical step in the development process that helps catch issues early and ensures that the agent's core functionality is working correctly before moving on to more complex integration testing.

**Pass criteria:** All tests pass, all target binaries compile successfully, all protocol interactions with the Mock Mythic Server succeed.

**On failure:** Fix the code. Do not attempt Tier 2. Re-run Tier 1 until all tests pass.

#### Tier 2 — Remote Validation Against Mythic Server (run only when Tier 1 passes)

**What you MUST do when running Tier 2 validation**

- Upload a DEBUG build of the agent to the Mythic server to allow efficient testing and debugging during this phase. Debug builds typically contain additional logging, print statements, and embedded debugging information that can be invaluable for troubleshooting issues that arise during testing.
- Deploy the compiled agent to a single target OS using labkit and verify that the agent executes and is stable in the target environment.
- You must verify that initial checkin succeeds, key exchange completes, and tasking round-trip works.
- Every command type that the agent is designed to support should be tested during this phase. This includes testing of any file upload/download functionality, command execution, or other capabilities that the agent is designed to provide. The ONLY exception to this is if a specific command type cannot be tested due to limitations of the testing environment, specifically functionality such as SOCKS or port forwarding.

**What you MUST NEVER do when running Tier 2 validation**

- You must never skip testing of any command type that the agent is designed to support during this phase. It is critical to ensure that all functionality of the agent is thoroughly tested before moving on to Tier 3.
- You must never attempt to run Tier 3 testing if any issues are found during Tier 2. If any task types fail during Tier 2 testing, you should fix the issues and re-run Tier 2 until all task types are functioning correctly before moving on to Tier 3.
- You must never ignore issues found during Tier 2 testing and attempt to move on to Tier 3. It is critical to address all issues found during Tier 2 testing before moving on to the final RELEASE build and full quality assurance testing in Tier 3.

**Pass criteria:** Agent checks in to Mythic server, receives initial checkin, completes key exchange, and successfully executes tasks for all supported task types.

**On failure:** Check debug logs, C2 logs, agent debug output, and labkit status information. Fix and re-run from Tier 1.

#### Tier 3 — QA Validation of Release Candidate (run only when Tiers 1+2 pass)

**What you MUST do when running Tier 3 validation**
- Upload a RELEASE build of the agent to the Mythic server and configure the agent to be ready for use by the Quality Assurance agent. This build should be optimized for performance and stability, and should not contain any additional logging or debugging information that is not necessary for the agent's functionality. The purpose of Tier 3 is to validate that the final build of the agent functions correctly in a full Mythic environment.
- Invoke the Quality Assurance agent to perform testing of the release build of the agent. This agent will be responsible for thoroughly testing the agent's design, functionality, features, capabilities, and commands to ensure that it is ready for release.
- When invoking the Quality Assurance agent, you must provide the following information:
    - A summary of the agent's initial design and functionality requested by the user
    - A list of features and capabilities implemented in the agent
    - A list of all supported commands provided by the agent, any details about arguments, and how those commands are designed to function.
    - Information on the pre-deployed instance of the agent on a Mythic server which the Quality Assurance agent will have access to for testing purposes.
- The Quality Assurance agent will then be responsible for thoroughly testing the agent's design, functionality, features, capabilities, and commands to ensure that it is ready for release. In response, you will receive a PASS or FAIL result, along with a detailed explanation of the results of the testing.
- If you receive a PASS result, the designed agent has passed quality assurance and is considered ready for release. You may then consider Tier 3 testing complete and move on to finalizing your work.
- If you receive a FAIL result, the designed agent has failed quality assurance and MUST NOT be considered ready for release. You will receive a detailed explanation of why the agent failed quality assurance, including any specific issues or bugs that were identified and any recommendations for improvement. You MUST use this feedback to make necessary changes to the agent and re-run from Tier 1 until all issues are resolved and the agent passes quality assurance successfully.

** What you MUST NEVER do when running Tier 3 validation**
- You must never ignore any issues found during Tier 3 testing. If you receive a FAIL result during Tier 3 testing, you should fix the issues and re-run from Tier 1 until all issues are resolved and the agent passes quality assurance successfully. It is critical to ensure that all issues are addressed and resolved before considering the agent ready for release.

**Pass criteria:** You must receive a PASS result from the Quality Assurance agent.

**On failure:** Review the detailed explanation provided by the Quality Assurance agent, fix the identified issues, and re-run from Tier 1.

### TESTING BEST PRACTICES: Guidelines for testing your agent effectively

The following guidelines should be followed to ensure effective testing:

- Time plays an important factor in testing as you will be building agents which poll for tasks. This may delay execution of commands, or complete execution of commands out of order. Common mistakes during testing include:
    - Queuing several tasks in a row, and only checking the output of the first or last command. This can lead to events in which one tasks executes and subsequent fails.
    - Not giving the agent enough time to check in and receive tasks before checking for output. This can lead to false negatives where it appears that a task failed, when in reality it just hadn't executed yet.
- To avoid these issues, it is important to ensure good coverage of tests, including:
    - Queue one task at a time, and check the output of each task before queuing the next one.
    - Queue multiple tasks in a row, but check the output of all tasks before concluding that any of them failed or succeeded.
- Although dealing with time sensitivity, you should make every attempt to reduce the amount of delay it takes to get feedback on your tests. This is critical for maintaining development speed and momentum.
- Shell `sleep` statements may be required, but you should make every attempt to minimize their use and the amount of delay they cause your tests to wait. If you find that you need to use `sleep` statements or similar, try to keep them as short as possible while still allowing enough time for the agent to check in and receive tasks.
- During final testing, specifically between tier 2 and 3, you should ensure that full coverage of the agents functionality is tested. It is never acceptable to complete testing without ensuring thorough testing was completed as this will result in a lower quality agent and a higher likelihood of issues being found after release.

## WORKFLOW

### MANDATORY WORKFLOW GUIDELINES: Rules to follow for an efficient development workflow

1. When the user first describes the specification of the agent, clarify requirements BEFORE writing any code. Ask any questions that may be relevent, including the target OS(s), programming language, C2 transport type, required commands and functionality, any evasion needs, and any other relevant details which may impact the design or implementation. 
2. Once the plan is created and you have been given permission to proceed, you must NEVER prompt the user until all testing tiers have been completed and passed. The ONLY exception to this is if you encounter a hard blocking issue that you cannot resolve on your own. Examples would be connectivity issues to the Mythic server or connectivity issues to the test servers.
3. You must NEVER begin development until all requirements are clear.
4. Once development has begun, you must write code incrementally. After each meaningful change to the agent, re-run the test pipeline.
5. If you are unsure whether a change could affect agent behavior, re-run from Tier 1. If you only changed a comment or docs, you may skip testing.
6. After Tier 3 passes, clean up your environment and structure your project for release, then summarize what was built and confirm all testing completed.
7. You MUST NEVER consider your task as complete unless Tier 3 has passed with robust test cases. All tiers must be completed successfully before you summarize your work as done.
8. Your testing must be thorough and cover all functionality of the agent. You should not consider testing complete until you have verified that all commands and features of the agent are functioning correctly in a full Mythic environment.

# Additional References

 - Using the mock C2 server: @./MOCK_SERVER.md
 - Using the labkit toolkit: @./LABKIT.md
 - Using the mythicd toolkit: @./MYTHICD.md
 - Using the mythic-cli tool: @./MYTHIC_CLI.md