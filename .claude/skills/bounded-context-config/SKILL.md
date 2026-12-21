---
name: bounded-context-config
description: Decide where runtime settings belong and organize application configuration by bounded context, especially URLs and values that vary between environments.
---

# Bounded context configuration

Use this skill when adding, moving, or reviewing runtime configuration in this repository.

## Structure

- Keep one top-level YAML section per bounded context, named after the context, such as `user_manager`, `backoffice`, `protocol`, `security`, and `audit`.
- Put the context's own base URL and runtime settings under its section. Use the same short key `url` in each section.
- Keep genuinely process-wide settings, such as listener settings and database connection strings, in their shared top-level sections.
- Mirror the YAML structure in typed Go config structs. Avoid one catch-all application struct that mixes fields owned by several contexts.
- Read a setting through its owning context in Go. Do not copy it into a second context's config field for convenience.

## Config or constant

Put a value in configuration when an operator may need to change it between environments or deployments without changing the code. Service URLs, credentials, connection strings, ports, and externally selected audiences are configuration.

Keep a value as a code constant when it is part of the application contract or release behavior and changing it requires a code change. Examples include supported permission names and fixed protocol claim names. Do not make a code-owned catalog configurable just because it is used by a context.

## Adding a setting

1. Identify the bounded context that owns and interprets the setting.
2. Decide whether environment or deployment differences require runtime configuration. Record the reasoning when the distinction is not obvious.
3. Add it under the owning context in the YAML and expose it in the matching Go config type with an explicit YAML tag.
4. Update environment examples and deployment manifests that supply the value.
5. Update code to read the typed field from its owning context.
6. Check all references for stale names and keep defaults explicit. Validate required deployment values at startup when missing values would make the service unusable.

Do not treat the presence of a value in configuration as authorization. Authentication and domain policy remain enforced by the owning context.
