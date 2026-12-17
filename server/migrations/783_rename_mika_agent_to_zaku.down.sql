-- Reverse the Mika -> Zaku rename. Guarded on the still-default Zaku values so a
-- workspace that further customized the agent is not silently rewritten back.
UPDATE agent SET description = replace(description, 'Zaku', 'Mika')
    WHERE system_key = 'zaku' AND description LIKE '%Zaku%';

UPDATE agent SET name = 'Mika'
    WHERE system_key = 'zaku' AND name = 'Zaku';

UPDATE agent SET system_key = 'mika' WHERE system_key = 'zaku';
