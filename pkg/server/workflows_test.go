package server_test

func (s *serverTestSuite) TestCreateWorkflow() {
	s.Run("Success", func() {
		// Should create a new workflow successfully
	})

	s.Run("MissingName", func() {
		// Should return an error if the name is missing
	})
}

func (s *serverTestSuite) TestGetWorkflow() {
	s.Run("Success", func() {
		// Should return the workflow details for a valid ID
	})

	s.Run("NotFound", func() {
		// Should return an error if the workflow does not exist
	})
}

func (s *serverTestSuite) TestUpdateWorkflow() {
	s.Run("Success", func() {
		// Should update the workflow details successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the workflow does not exist
	})

	s.Run("InvalidUpdate", func() {
		// Should return error if a field is not updatable
	})
}

func (s *serverTestSuite) TestDeleteWorkflow() {
	s.Run("Success", func() {
		// Should delete the workflow successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the workflow does not exist
	})
}
