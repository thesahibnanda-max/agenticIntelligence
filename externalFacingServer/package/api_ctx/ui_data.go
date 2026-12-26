package apiCtx

func (c *apiContext) GetProjectsCurl() CurlInformation {
	return c.information.GetProjectsCurl
}

func (c *apiContext) GetLatestEventsCurl() CurlInformation {
	return c.information.GetLatestEventsCurl
}

func (c *apiContext) GetPredictionsCurl() CurlInformation {
	return c.information.GetPredictionsCurl
}

func (c *apiContext) SearchAnalysisCallsCurl() CurlInformation {
	return c.information.SearchAnalysisCallsCurl
}

func (c *apiContext) GetAnalysisFacetsCurl() CurlInformation {
	return c.information.GetAnalysisFacetsCurl
}

func (c *apiContext) GetAnalysisSummaryCurl() CurlInformation {
	return c.information.GetAnalysisSummaryCurl
}

func (c *apiContext) GetAnalysisSeriesCurl() CurlInformation {
	return c.information.GetAnalysisSeriesCurl
}

func (c *apiContext) GetAnalysisDurationsCurl() CurlInformation {
	return c.information.GetAnalysisDurationsCurl
}

func (c *apiContext) GetAnalysisHeatmapCurl() CurlInformation {
	return c.information.GetAnalysisHeatmapCurl
}

func (c *apiContext) GetAnalysisToolsCurl() CurlInformation {
	return c.information.GetAnalysisToolsCurl
}

func (c *apiContext) ComputeAnalysisFunnelCurl() CurlInformation {
	return c.information.ComputeAnalysisFunnelCurl
}

func (c *apiContext) GetAnalysisFlowCurl() CurlInformation {
	return c.information.GetAnalysisFlowCurl
}

func (c *apiContext) SearchAnalysisSessionsCurl() CurlInformation {
	return c.information.SearchAnalysisSessionsCurl
}

func (c *apiContext) SearchAnalysisFindingsCurl() CurlInformation {
	return c.information.SearchAnalysisFindingsCurl
}
