package eloquentfilter

import (
	"github.com/mehdi-fathi/eloquent-filter/builder"
	"github.com/mehdi-fathi/eloquent-filter/clause"
	"github.com/mehdi-fathi/eloquent-filter/command"
	"github.com/mehdi-fathi/eloquent-filter/detect"
	"github.com/mehdi-fathi/eloquent-filter/helpers"
	"github.com/mehdi-fathi/eloquent-filter/model"
	"github.com/mehdi-fathi/eloquent-filter/request"
)

// Public types stay on the root import path.
type (
	Query                        = model.Query
	FilterModel                  = model.FilterModel
	RelationMeta                 = model.RelationMeta
	EloquentFilterError          = helpers.EloquentFilterError
	RateLimitError               = helpers.RateLimitError
	BaseClause                   = clause.BaseClause
	Clause                       = clause.Clause
	DetectionDbFactory           = detect.DetectionDbFactory
	DetectionEloquentFactory     = detect.DetectionEloquentFactory
	DetectorConditionDbCondition = detect.DetectorConditionDbCondition
	DetectorConditionCondition   = detect.DetectorConditionCondition
	QueryFilterCore              = detect.QueryFilterCore
	QueryFilterCoreFactory       = detect.QueryFilterCoreFactory
	DBBuilderQueryByCondition    = detect.DBBuilderQueryByCondition
	MainBuilderQueryByCondition  = detect.MainBuilderQueryByCondition
	RequestFilter                = request.RequestFilter
	FilterExplainSnapshot        = request.FilterExplainSnapshot
	ResponseFilter               = request.ResponseFilter
	DbBuilderWrapper             = builder.DbBuilderWrapper
	EloquentModelBuilderWrapper  = builder.EloquentModelBuilderWrapper
	FilterBuilderProxy           = builder.FilterBuilderProxy
	DBQueryFilterBuilder         = builder.DBQueryFilterBuilder
	EloquentQueryFilterBuilder   = builder.EloquentQueryFilterBuilder
	MakeEloquentFilter           = command.MakeEloquentFilter
)

// Public helpers stay on the root import path.
var (
	SafeIdentifier                   = helpers.SafeIdentifier
	IsAssocMap                       = helpers.IsAssocMap
	IsList                           = helpers.IsList
	AsMap                            = helpers.AsMap
	AsList                           = helpers.AsList
	ArraySliceKeys                   = helpers.ArraySliceKeys
	ConvertRelationArrayRequestToStr = helpers.ConvertRelationArrayRequestToStr
	EncodeWithSalt                   = helpers.EncodeWithSalt
	DecodeWithSalt                   = helpers.DecodeWithSalt
	CreateFuzzyPattern               = helpers.CreateFuzzyPattern
	NewFilterModel                   = model.NewFilterModel
	CustomMethodName                 = model.CustomMethodName
	DefaultDetections                = detect.DefaultDetections
	NewDetectionDbFactory            = detect.NewDetectionDbFactory
	NewDetectionEloquentFactory      = detect.NewDetectionEloquentFactory
	NewDetectorConditionDbCondition  = detect.NewDetectorConditionDbCondition
	NewDetectorConditionCondition    = detect.NewDetectorConditionCondition
	NewQueryFilterCore               = detect.NewQueryFilterCore
	AssertRelationPath               = clause.AssertRelationPath
	NewDbBuilderWrapper              = builder.NewDbBuilderWrapper
	NewEloquentModelBuilderWrapper   = builder.NewEloquentModelBuilderWrapper
	CreateDbQueryBuilder             = builder.CreateDbQueryBuilder
	CreateEloquentQueryBuilder       = builder.CreateEloquentQueryBuilder
	NewFilterExplainSnapshot         = request.NewFilterExplainSnapshot
	NewResponseFilter                = request.NewResponseFilter
)
