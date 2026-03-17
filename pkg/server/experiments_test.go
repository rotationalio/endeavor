package server_test

func (s *serverTestSuite) TestListExperiments() {
	s.T().Skip("Skipping test due to models refactor")

	s.Run("NoExperiments", func() {
		// Should return a an empyt list of experiments
	})

	s.Run("MultipleExperiments", func() {
		// Should return a list of all experiments
	})
}

func (s *serverTestSuite) TestCreateExperiment() {
	s.T().Skip("Skipping test due to model refactor")

	s.Run("Success", func() {
		// Should create a new experiment successfully
	})

	s.Run("NoTestCases", func() {
		// Should return an error if no test cases are provided
	})

	s.Run("MissingTask", func() {
		// Should return an error if a task is missing
	})

	s.Run("InvalidTaskType", func() {
		// Should return an error if a task type is invalid
	})

	s.Run("NoExperimentRun", func() {
		// Should NOT create a run when in draft mode
	})
}

func (s *serverTestSuite) TestGetExperiment() {
	s.T().Skip("Skipping test due to models refactor")

	s.Run("Success", func() {
		// Should return the experiment details for a valid ID
	})

	s.Run("NotFound", func() {
		// Should return a 404 error if the experiment does not exist
	})
}

func (s *serverTestSuite) TestUpdateExperiment() {
	s.T().Skip("Skipping test due to models refactor")

	s.Run("Success", func() {
		// Should update the experiment details successfully
	})

	s.Run("MissingName", func() {
		// Should return an error if the name is missing
	})

	s.Run("NotFound", func() {
		// Should return a 404 error if the experiment does not exist
	})

	s.Run("CannotChangeModelID", func() {
		// Test cannot change model ID in non-draft status
	})

	s.Run("CannotChangePromptTemplateID", func() {
		// Test cannot change prompt template ID in non-draft status
	})

	s.Run("CannotChangeModelParams", func() {
		// Test cannot change model params in non-draft status
	})

	s.Run("ChangeStatusToReady", func() {
		// Test changing status to ready from draft mode
	})

	s.Run("ChangeStatusToDraft", func() {
		// Should NOT be able to change status to draft
	})

	s.Run("ChangeStatusToArchived", func() {
		// Should be able to change status to archived
	})
}

func (s *serverTestSuite) TestDeleteExperiment() {
	s.T().Skip("Skipping test due to models refactor")

	s.Run("Success", func() {
		// Should delete the experiment successfully
	})

	s.Run("NotFound", func() {
		// Should return a 404 error if the experiment does not exist
	})
}

func (s *serverTestSuite) TestCloneExperiment() {
	s.T().Skip("Skipping test due to models refactor")

	s.Run("Success", func() {
		// Should clone the experiment successfully
	})

	s.Run("NotFound", func() {
		// Should return a 404 error if the experiment does not exist
	})
}
