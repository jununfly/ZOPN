-- Rename the built-in Chief of Staff agent from "Mika" to "Zaku".
--
-- The agent's identity is its system_key, so that is the load-bearing change:
-- without it the renamed code (ZakuSystemKey = "zaku") would not find existing
-- rows via GetAgentBySystemKey and would provision a SECOND agent per workspace.
-- The name/description updates are guarded to still-default values only, so a
-- workspace that renamed the agent or rewrote its description is left alone.
UPDATE agent SET system_key = 'zaku' WHERE system_key = 'mika';

UPDATE agent SET name = 'Zaku'
    WHERE system_key = 'zaku' AND name = 'Mika';

UPDATE agent SET description = replace(description, 'Mika', 'Zaku')
    WHERE system_key = 'zaku' AND description LIKE '%Mika%';
