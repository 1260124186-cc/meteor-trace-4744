A repeated close request is reported as successful even though the lifecycle transition should reject a session that is already closed. The second close must be exposed as HTTP 409.
