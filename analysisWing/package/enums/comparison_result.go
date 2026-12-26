package enums

type ComparisonResult string

const (
	BetterResult            ComparisonResult = "BETTER"
	EqualResult             ComparisonResult = "EQUAL"
	MixedResult             ComparisonResult = "MIXED"
	NoClearDifferenceResult ComparisonResult = "NO_CLEAR_DIFFERENCE"
	NotEnoughDataResult     ComparisonResult = "NOT_ENOUGH_DATA"
)
