The supported window adds agentgateway v1.8.0 and v1.8.1. Since v1.8 a hybrid gateway lists the
resources its config file defines next to the database ones, so the provider now follows the
database entry for state and treats only a database resource as already existing. A config file that
sets settings fields no longer makes `agentgateway_llm_settings` or `agentgateway_mcp_settings` fail
with a misleading `already exists` before the gateway can report the file-owned field.
