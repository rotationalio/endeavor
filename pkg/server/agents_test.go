package server_test

func (s *serverTestSuite) TestListAgents() {
	s.Run("NoAgents", func() {
		// Should return an empty list if no agents exist
	})

	s.Run("MultipleAgents", func() {
		// Should return a list of all agents
	})

	s.Run("Pagination", func() {
		// Should paginate results
	})
}

func (s *serverTestSuite) TestCreateAgent() {
	s.Run("Success", func() {
		// Should create a new agent successfully
	})

	s.Run("MissingName", func() {
		// Should return an error if the name is missing
	})
}

func (s *serverTestSuite) TestGetAgent() {
	s.Run("Success", func() {
		// Should return the agent details for a valid ID
	})

	s.Run("NotFound", func() {
		// Should return an error if the agent does not exist
	})
}

func (s *serverTestSuite) TestUpdateAgent() {
	s.Run("Success", func() {
		// Should update the agent details successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the agent does not exist
	})

	s.Run("InvalidUpdate", func() {
		// Should return error if a field is not updatable
	})
}

func (s *serverTestSuite) TestDeleteAgent() {
	s.Run("Success", func() {
		// Should delete the agent successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the agent does not exist
	})
}
