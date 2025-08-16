package server_test

func (s *serverTestSuite) TestListMetrics() {
	s.Run("NoMetrics", func() {
		// Should return an empty list if no metrics exist
	})

	s.Run("MultipleMetrics", func() {
		// Should return a list of metrics
	})

	s.Run("Pagination", func() {
		// Should paginate results
	})
}

func (s *serverTestSuite) TestCreateMetric() {
	s.Run("Success", func() {
		// Should create a new metric successfully
	})

	s.Run("MissingName", func() {
		// Should return an error if the name is missing
	})

	s.Run("InvalidType", func() {
		// Should return an error if the type is invalid
	})
}

func (s *serverTestSuite) TestGetMetric() {
	s.Run("Success", func() {
		// Should return the metric details for a valid ID
	})

	s.Run("NotFound", func() {
		// Should return an error if the metric does not exist
	})
}

func (s *serverTestSuite) TestUpdateMetric() {
	s.Run("Success", func() {
		// Should update the metric details successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the metric does not exist
	})

	s.Run("InvalidUpdate", func() {
		// Should return error if a field is not updatable
	})
}

func (s *serverTestSuite) TestDeleteMetric() {
	s.Run("Success", func() {
		// Should delete the metric successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the metric does not exist
	})
}
