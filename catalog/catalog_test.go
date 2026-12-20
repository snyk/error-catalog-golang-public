/*
 * © 2026 Snyk Limited
 *
 * Licensed under the Apache License, Version 2.0 (the 'License');
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an 'AS IS' BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package catalog_test

import (
	"reflect"
	"testing"

	"github.com/snyk/error-catalog-golang-public/catalog"
	"github.com/snyk/error-catalog-golang-public/snyk_errors"
	"github.com/snyk/error-catalog-golang-public/aibom"
	"github.com/snyk/error-catalog-golang-public/cli"
	"github.com/snyk/error-catalog-golang-public/code"
	"github.com/snyk/error-catalog-golang-public/custombaseimages"
	"github.com/snyk/error-catalog-golang-public/fix"
	"github.com/snyk/error-catalog-golang-public/integration"
	"github.com/snyk/error-catalog-golang-public/isolatedbuilds"
	"github.com/snyk/error-catalog-golang-public/openapi"
	"github.com/snyk/error-catalog-golang-public/opensource/ecosystems"
	"github.com/snyk/error-catalog-golang-public/opensource/project/issues"
	"github.com/snyk/error-catalog-golang-public/opensource/project/snapshots"
	"github.com/snyk/error-catalog-golang-public/opensource/unmanaged"
	"github.com/snyk/error-catalog-golang-public/policies"
	"github.com/snyk/error-catalog-golang-public/prchecks"
	"github.com/snyk/error-catalog-golang-public/purl/vulnerabilities"
	"github.com/snyk/error-catalog-golang-public/rift"
	"github.com/snyk/error-catalog-golang-public/sbomexport"
	"github.com/snyk/error-catalog-golang-public/sbomtest"
	"github.com/snyk/error-catalog-golang-public/scm"
	"github.com/snyk/error-catalog-golang-public/secrets"
	"github.com/snyk/error-catalog-golang-public/snyk"
	"github.com/snyk/error-catalog-golang-public/supplychain"
	"github.com/snyk/error-catalog-golang-public/target"
	"github.com/snyk/error-catalog-golang-public/uploadrevision"
	"github.com/snyk/error-catalog-golang-public/workspace"
)

// TestByCode_KnownCodes checks ByCode against the constructor of every error
// in the catalog, naming the offending code on failure.
func TestByCode_KnownCodes(t *testing.T) {
	tests := []struct {
		code string
		want snyk_errors.Error
	}{
		{code: "PR-FAILURES-0001", want: fix.NewFixScenarioNotSupportedError("")},
		{code: "PR-FAILURES-0002", want: fix.NewSCMRateLimitError("")},
		{code: "PR-FAILURES-0003", want: fix.NewUnauthorisedAccessError("")},
		{code: "SNYK-0001", want: snyk.NewTooManyRequestsError("")},
		{code: "SNYK-0002", want: snyk.NewNotImplementedError("")},
		{code: "SNYK-0003", want: snyk.NewBadRequestError("")},
		{code: "SNYK-0004", want: snyk.NewTimeoutError("")},
		{code: "SNYK-0005", want: snyk.NewUnauthorisedError("")},
		{code: "SNYK-0006", want: snyk.NewTestLimitReachedError("")},
		{code: "SNYK-0007", want: snyk.NewTagsForOrganizationWithoutGroupError("")},
		{code: "SNYK-0008", want: snyk.NewBadGatewayError("")},
		{code: "SNYK-0009", want: snyk.NewServiceUnavailableError("")},
		{code: "SNYK-0010", want: snyk.NewRequirementsNotMetError("")},
		{code: "SNYK-0099", want: snyk.NewMaintenanceWindowError("")},
		{code: "SNYK-9999", want: snyk.NewServerError("")},
		{code: "SNYK-AIBOM-0001", want: aibom.NewInternalError("")},
		{code: "SNYK-AIBOM-0002", want: aibom.NewForbiddenError("")},
		{code: "SNYK-AIBOM-0003", want: aibom.NewNoSupportedFilesError("")},
		{code: "SNYK-CBI-0001", want: custombaseimages.NewVersioningSchemaDoesNotSupportTagError("")},
		{code: "SNYK-CBI-0002", want: custombaseimages.NewRequiredParameterNotProvidedError("")},
		{code: "SNYK-CBI-0003", want: custombaseimages.NewProjectDoesNotExistError("")},
		{code: "SNYK-CBI-0004", want: custombaseimages.NewProjectIsNotContainerImageError("")},
		{code: "SNYK-CBI-0005", want: custombaseimages.NewProjectDoesNotBelongToGroupError("")},
		{code: "SNYK-CBI-0006", want: custombaseimages.NewRequestIdsDoNotMatchError("")},
		{code: "SNYK-CBI-0007", want: custombaseimages.NewRequestBodyAttributesMissingError("")},
		{code: "SNYK-CBI-0008", want: custombaseimages.NewInvalidPaginationCursorError("")},
		{code: "SNYK-CBI-0009", want: custombaseimages.NewUnableToSortByVersionError("")},
		{code: "SNYK-CBI-0010", want: custombaseimages.NewUpdateVersioningSchemaFailError("")},
		{code: "SNYK-CBI-0011", want: custombaseimages.NewProjectAlreadyLinkedError("")},
		{code: "SNYK-CBI-0012", want: custombaseimages.NewVersioningSchemaMissingError("")},
		{code: "SNYK-CBI-0013", want: custombaseimages.NewVersioningSchemaInapplicableError("")},
		{code: "SNYK-CBI-0014", want: custombaseimages.NewImageNotFoundError("")},
		{code: "SNYK-CBI-0015", want: custombaseimages.NewImageDoesNotExistError("")},
		{code: "SNYK-CBI-0016", want: custombaseimages.NewImageUpdateFailedError("")},
		{code: "SNYK-CBI-0017", want: custombaseimages.NewPropertiesRetrievalFailedError("")},
		{code: "SNYK-CBI-0018", want: custombaseimages.NewImageCollectionRetrievalFailedError("")},
		{code: "SNYK-CBI-0019", want: custombaseimages.NewCreateVersioningSchemaFailError("")},
		{code: "SNYK-CLI-0000", want: cli.NewGeneralCLIFailureError("")},
		{code: "SNYK-CLI-0001", want: cli.NewConfigEnvironmentFailedError("")},
		{code: "SNYK-CLI-0002", want: cli.NewConfigEnvironmentConsistencyIssueError("")},
		{code: "SNYK-CLI-0003", want: cli.NewEmptyFlagOptionError("")},
		{code: "SNYK-CLI-0004", want: cli.NewInvalidFlagOptionError("")},
		{code: "SNYK-CLI-0005", want: cli.NewGetVulnsFromResourceFailedError("")},
		{code: "SNYK-CLI-0006", want: cli.NewAuthConfigError("")},
		{code: "SNYK-CLI-0007", want: cli.NewCommandArgsError("")},
		{code: "SNYK-CLI-0008", want: cli.NewNoSupportedFilesFoundError("")},
		{code: "SNYK-CLI-0009", want: cli.NewTooManyVulnerablePathsError("")},
		{code: "SNYK-CLI-0010", want: cli.NewValidationFailureError("")},
		{code: "SNYK-CLI-0011", want: cli.NewGeneralSCAFailureError("")},
		{code: "SNYK-CLI-0012", want: cli.NewGeneralIACFailureError("")},
		{code: "SNYK-CLI-0013", want: cli.NewGeneralSASTFailureError("")},
		{code: "SNYK-CLI-0014", want: cli.NewFeatureUnderDevelopmentError("")},
		{code: "SNYK-CLI-0015", want: cli.NewCommandIsExperimentalError("")},
		{code: "SNYK-CLI-0016", want: cli.NewFeatureNotEnabledError("")},
		{code: "SNYK-CLI-0017", want: cli.NewDNSResolutionError("")},
		{code: "SNYK-CLI-0018", want: cli.NewNetworkTimeoutError("")},
		{code: "SNYK-CLI-0019", want: cli.NewNetworkUnreachableError("")},
		{code: "SNYK-CLI-0020", want: cli.NewTLSCertificateError("")},
		{code: "SNYK-CLI-0021", want: cli.NewConnectionRefusedError("")},
		{code: "SNYK-CLI-0022", want: cli.NewGenericNetworkError("")},
		{code: "SNYK-CLI-0023", want: cli.NewGeneralSecretsFailureError("")},
		{code: "SNYK-CLI-0024", want: cli.NewDataRenderingError("")},
		{code: "SNYK-CLI-0025", want: cli.NewTerminatedBySignalError("")},
		{code: "SNYK-CLI-0026", want: cli.NewCommandTimeoutError("")},
		{code: "SNYK-CLI-0027", want: cli.NewConnectionResetError("")},
		{code: "SNYK-CLI-0028", want: cli.NewProxyConnectionError("")},
		{code: "SNYK-CLI-0029", want: cli.NewInvalidMachineIDError("")},
		{code: "SNYK-CLI-0030", want: cli.NewMachineIDFileUnreadableError("")},
		{code: "SNYK-CLI-0031", want: cli.NewMachineIDNotPersistedError("")},
		{code: "SNYK-CLI-0032", want: cli.NewTokenScoperError("")},
		{code: "SNYK-CLI-0033", want: cli.NewConfigProfileNotFoundError("")},
		{code: "SNYK-CLI-0034", want: cli.NewInvalidConfigProfileNameError("")},
		{code: "SNYK-CLI-0035", want: cli.NewConfigProfileUnreadableError("")},
		{code: "SNYK-CLI-0036", want: cli.NewConfigProfileDirectoryInvalidError("")},
		{code: "SNYK-CLI-0037", want: cli.NewConfigProfilesUnavailableError("")},
		{code: "SNYK-CLI-0038", want: cli.NewInstallOrUninstallFailedError("")},
		{code: "SNYK-CLI-0039", want: cli.NewExternalProgramFailedError("")},
		{code: "SNYK-CLI-0040", want: cli.NewConfigFileInWorkingDirectoryIgnoredError("")},
		{code: "SNYK-CLI-0041", want: cli.NewConfigFileInvalidError("")},
		{code: "SNYK-CLI-0042", want: cli.NewConfigNotPersistedError("")},
		{code: "SNYK-CODE-0001", want: code.NewAnalysisFileCountLimitExceededError("")},
		{code: "SNYK-CODE-0002", want: code.NewAnalysisResultSizeLimitExceededError("")},
		{code: "SNYK-CODE-0003", want: code.NewAnalysisTargetSizeLimitExceededError("")},
		{code: "SNYK-CODE-0004", want: code.NewAnalysisFileNameLengthLimitExceededError("")},
		{code: "SNYK-CODE-0005", want: code.NewFeatureIsNotEnabledError("")},
		{code: "SNYK-CODE-0006", want: code.NewUnsupportedProjectError("")},
		{code: "SNYK-CODE-0007", want: code.NewRuleExtensionAlreadyExistsForGroupError("")},
		{code: "SNYK-CODE-0009", want: code.NewGroupAssignmentMustBeForAdminGroupError("")},
		{code: "SNYK-CODE-0010", want: code.NewOrgOutsideAdminGroupError("")},
		{code: "SNYK-CODE-0011", want: code.NewRuleExtensionsLimitReachedError("")},
		{code: "SNYK-CODE-0012", want: code.NewTestRuleExtensionAlreadyPublishedForGroupError("")},
		{code: "SNYK-CODE-0013", want: code.NewTestIDNotFoundError("")},
		{code: "SNYK-CODE-0014", want: code.NewTestResultsExpiredError("")},
		{code: "SNYK-CODE-0015", want: code.NewSuggestionsNotEnabledError("")},
		{code: "SNYK-INTEGRATION-0001", want: integration.NewIntegrationNotFoundError("")},
		{code: "SNYK-OPENAPI-0001", want: openapi.NewBadRequestError("")},
		{code: "SNYK-OPENAPI-0002", want: openapi.NewForbiddenError("")},
		{code: "SNYK-OPENAPI-0003", want: openapi.NewNotAcceptableError("")},
		{code: "SNYK-OPENAPI-0004", want: openapi.NewNotFoundError("")},
		{code: "SNYK-OPENAPI-0005", want: openapi.NewMethodNotAllowedError("")},
		{code: "SNYK-OPENAPI-0006", want: openapi.NewRequestEntityTooLargeError("")},
		{code: "SNYK-OPENAPI-0007", want: openapi.NewUnauthorizedError("")},
		{code: "SNYK-OPENAPI-0008", want: openapi.NewUnsupportedMediaTypeError("")},
		{code: "SNYK-OPENAPI-0009", want: openapi.NewConflictError("")},
		{code: "SNYK-OS-0001", want: ecosystems.NewUnparseableManifestError("")},
		{code: "SNYK-OS-0002", want: ecosystems.NewUnparseableLockFileError("")},
		{code: "SNYK-OS-0003", want: ecosystems.NewUnknownDependencyVersionError("")},
		{code: "SNYK-OS-0004", want: ecosystems.NewMissingHeaderError("")},
		{code: "SNYK-OS-0005", want: ecosystems.NewMissingPayloadError("")},
		{code: "SNYK-OS-0006", want: ecosystems.NewUnprocessableFileError("")},
		{code: "SNYK-OS-0007", want: ecosystems.NewCannotGetFileFromSourceError("")},
		{code: "SNYK-OS-0008", want: ecosystems.NewMissingEnvironmentVariableError("")},
		{code: "SNYK-OS-0009", want: ecosystems.NewBrokeredConnectionNotSupportedError("")},
		{code: "SNYK-OS-0010", want: ecosystems.NewGitCloneFailedError("")},
		{code: "SNYK-OS-0011", want: ecosystems.NewUnsupportedPlatformError("")},
		{code: "SNYK-OS-0012", want: ecosystems.NewEmptyManifestError("")},
		{code: "SNYK-OS-0013", want: ecosystems.NewSnykAppRequiredForBrokeredConnectionError("")},
		{code: "SNYK-OS-7001", want: cli.NewConnectionTimeoutError("")},
		{code: "SNYK-OS-8001", want: isolatedbuilds.NewInvalidRequestError("")},
		{code: "SNYK-OS-8002", want: isolatedbuilds.NewBuildEnvironmentNotFoundError("")},
		{code: "SNYK-OS-8003", want: isolatedbuilds.NewUnsupportedEcosystemError("")},
		{code: "SNYK-OS-8004", want: isolatedbuilds.NewSsoReAuthRequiredError("")},
		{code: "SNYK-OS-8005", want: isolatedbuilds.NewProjectTooBigError("")},
		{code: "SNYK-OS-8006", want: isolatedbuilds.NewDefaultImageNotFoundError("")},
		{code: "SNYK-OS-9000", want: sbomexport.NewInternalServerError("")},
		{code: "SNYK-OS-9001", want: sbomexport.NewUnexpectedDepGraphResponseError("")},
		{code: "SNYK-OS-9002", want: sbomexport.NewUnexpectedParseDepGraphError("")},
		{code: "SNYK-OS-9003", want: sbomexport.NewIaCOrSASTProjectError("")},
		{code: "SNYK-OS-9004", want: sbomexport.NewUnsupportedProjectError("")},
		{code: "SNYK-OS-9005", want: sbomexport.NewDepGraphResponseError("")},
		{code: "SNYK-OS-9006", want: sbomexport.NewMissingAuthTokenError("")},
		{code: "SNYK-OS-9007", want: sbomexport.NewEmptyRequestBodyError("")},
		{code: "SNYK-OS-9008", want: sbomexport.NewInvalidDepGraphError("")},
		{code: "SNYK-OS-DOTNET-0001", want: ecosystems.NewUnsupportedManifestFileError("")},
		{code: "SNYK-OS-DOTNET-0002", want: ecosystems.NewUnsupportedTargetFrameworkError("")},
		{code: "SNYK-OS-DOTNET-0003", want: ecosystems.NewMissingStaticMainFunctionError("")},
		{code: "SNYK-OS-DOTNET-0004", want: ecosystems.NewPublishFailedError("")},
		{code: "SNYK-OS-DOTNET-0005", want: ecosystems.NewFailedToAccessPrivatePackageSourceError("")},
		{code: "SNYK-OS-DOTNET-0006", want: ecosystems.NewMissingMSBuildConditionError("")},
		{code: "SNYK-OS-DOTNET-0007", want: ecosystems.NewNoTargetFrameworksFoundError("")},
		{code: "SNYK-OS-DOTNET-0008", want: ecosystems.NewOutdatedSDKVersionRequestedError("")},
		{code: "SNYK-OS-DOTNET-0009", want: ecosystems.NewProjectSkippedAndNotFoundError("")},
		{code: "SNYK-OS-DOTNET-0010", want: ecosystems.NewNugetDependenciesSpaceLimitExceededError("")},
		{code: "SNYK-OS-DOTNET-0011", want: ecosystems.NewRestoreFailedError("")},
		{code: "SNYK-OS-DOTNET-0012", want: ecosystems.NewCpmVersionOverrideError("")},
		{code: "SNYK-OS-DOTNET-0013", want: ecosystems.NewCpmMissingPackageVersionError("")},
		{code: "SNYK-OS-DOTNET-0014", want: ecosystems.NewCpmDisabledOrMissingVersionError("")},
		{code: "SNYK-OS-DOTNET-0015", want: ecosystems.NewIncompatibleTargetFrameworkError("")},
		{code: "SNYK-OS-DOTNET-0016", want: ecosystems.NewProjectFileNotFoundError("")},
		{code: "SNYK-OS-DOTNET-0017", want: ecosystems.NewProjectTargetFrameworkMismatchError("")},
		{code: "SNYK-OS-DOTNET-0018", want: ecosystems.NewFloatingVersionWithPackageSourceCooldownError("")},
		{code: "SNYK-OS-GO-0001", want: ecosystems.NewPrivateModuleError("")},
		{code: "SNYK-OS-GO-0002", want: ecosystems.NewGoModFileMissingError("")},
		{code: "SNYK-OS-GO-0003", want: ecosystems.NewSsoReAuthRequiredError("")},
		{code: "SNYK-OS-GO-0004", want: ecosystems.NewIncompleteProjectError("")},
		{code: "SNYK-OS-GO-0005", want: ecosystems.NewInconsistentVendoringError("")},
		{code: "SNYK-OS-GO-0006", want: ecosystems.NewUnsupportedExternalFileGenerationSCMError("")},
		{code: "SNYK-OS-GO-0007", want: ecosystems.NewUnableToAccessPrivateDepsError("")},
		{code: "SNYK-OS-GO-0008", want: ecosystems.NewUnableToUseCredentialsError("")},
		{code: "SNYK-OS-GO-0009", want: ecosystems.NewToolchainNotAvailableError("")},
		{code: "SNYK-OS-GO-0010", want: ecosystems.NewGolangSpaceLimitExceededError("")},
		{code: "SNYK-OS-GO-0011", want: ecosystems.NewGolangNoSecureProtocolFoundError("")},
		{code: "SNYK-OS-GO-0012", want: ecosystems.NewGolangConnectionResetByPeerError("")},
		{code: "SNYK-OS-GO-0013", want: ecosystems.NewGolangInvalidZipFileError("")},
		{code: "SNYK-OS-GO-0014", want: ecosystems.NewGolangVersionMismatchError("")},
		{code: "SNYK-OS-GO-0015", want: ecosystems.NewGolangInvalidGoVersionError("")},
		{code: "SNYK-OS-GO-0016", want: ecosystems.NewGolangDialTcpTimeoutError("")},
		{code: "SNYK-OS-GO-0017", want: ecosystems.NewGolangHostKeyVerificationFailedError("")},
		{code: "SNYK-OS-GO-0018", want: ecosystems.NewGolangMissingModuleDeclarationError("")},
		{code: "SNYK-OS-GO-0019", want: ecosystems.NewGolangModuleVersionConstraintNotMetError("")},
		{code: "SNYK-OS-MAVEN-0001", want: ecosystems.NewMissingRequirementFromPomError("")},
		{code: "SNYK-OS-MAVEN-0002", want: ecosystems.NewUnableToResolveValueForPropertyError("")},
		{code: "SNYK-OS-MAVEN-0003", want: ecosystems.NewUnableToResolveVersionForPropertyError("")},
		{code: "SNYK-OS-MAVEN-0004", want: ecosystems.NewCyclicPropertyDetectedInPomFileError("")},
		{code: "SNYK-OS-MAVEN-0005", want: ecosystems.NewUnableToParseXMLError("")},
		{code: "SNYK-OS-MAVEN-0006", want: ecosystems.NewInvalidCoordinatesError("")},
		{code: "SNYK-OS-MAVEN-0007", want: ecosystems.NewSkippedGroupError("")},
		{code: "SNYK-OS-MAVEN-0008", want: ecosystems.NewPomFileNotFoundError("")},
		{code: "SNYK-OS-MAVEN-0009", want: ecosystems.NewMissingProjectFromPomError("")},
		{code: "SNYK-OS-MAVEN-0010", want: ecosystems.NewCannotResolveTargetPomFromXmlError("")},
		{code: "SNYK-OS-MAVEN-0011", want: ecosystems.NewCannotResolveTargetPomFromRepoError("")},
		{code: "SNYK-OS-MAVEN-0012", want: ecosystems.NewCannotGetBuildFileFromRepoError("")},
		{code: "SNYK-OS-MAVEN-0013", want: ecosystems.NewCannotCreateGitHostError("")},
		{code: "SNYK-OS-MAVEN-0014", want: ecosystems.NewNoReleasedVersionForVersionsRangeError("")},
		{code: "SNYK-OS-MAVEN-0015", want: ecosystems.NewSourceNotSupportedError("")},
		{code: "SNYK-OS-MAVEN-0016", want: ecosystems.NewTimeoutWhenProcessingTheDepTreeError("")},
		{code: "SNYK-OS-MAVEN-0017", want: ecosystems.NewCannotReachConfiguredRepositoryError("")},
		{code: "SNYK-OS-MAVEN-0018", want: ecosystems.NewFailedToBuildMavenProjectError("")},
		{code: "SNYK-OS-NODEJS-0001", want: ecosystems.NewNoRepoFoundForTheNPMPackageError("")},
		{code: "SNYK-OS-NODEJS-0002", want: ecosystems.NewCouldNotParseNPMRegistryURLError("")},
		{code: "SNYK-OS-NODEJS-0003", want: ecosystems.NewCouldNotFindBrokerURLError("")},
		{code: "SNYK-OS-NODEJS-0004", want: ecosystems.NewUnableToReplaceBrokerURLError("")},
		{code: "SNYK-OS-NODEJS-0005", want: ecosystems.NewBadNPMVersionError("")},
		{code: "SNYK-OS-NODEJS-0006", want: ecosystems.NewUnknownBlobEncodingOnGithubError("")},
		{code: "SNYK-OS-NODEJS-0007", want: ecosystems.NewNoResultsFromForkerProcessesError("")},
		{code: "SNYK-OS-NODEJS-0008", want: ecosystems.NewChildProcessExecutionError("")},
		{code: "SNYK-OS-NODEJS-0009", want: ecosystems.NewNoValidPackageUpgradesError("")},
		{code: "SNYK-OS-NODEJS-0010", want: ecosystems.NewNoDependencyUpdatesError("")},
		{code: "SNYK-OS-NODEJS-0011", want: ecosystems.NewCouldNotParseJSONFileError("")},
		{code: "SNYK-OS-NODEJS-0012", want: ecosystems.NewBase64EncodeError("")},
		{code: "SNYK-OS-NODEJS-0013", want: ecosystems.NewBase64DecodeError("")},
		{code: "SNYK-OS-NODEJS-0014", want: ecosystems.NewMissingSupportedFileError("")},
		{code: "SNYK-OS-NODEJS-0015", want: ecosystems.NewInvalidConfigurationError("")},
		{code: "SNYK-OS-NODEJS-0016", want: ecosystems.NewPnpmOutOfSyncError("")},
		{code: "SNYK-OS-NODEJS-0017", want: ecosystems.NewPnpmUnsupportedLockfileVersionError("")},
		{code: "SNYK-OS-NODEJS-0019", want: ecosystems.NewYarnPackageNotFoundError("")},
		{code: "SNYK-OS-NODEJS-0020", want: ecosystems.NewUnableToReachRegistryError("")},
		{code: "SNYK-OS-NODEJS-0021", want: ecosystems.NewOutdatedYarnLockFileError("")},
		{code: "SNYK-OS-NODEJS-0022", want: ecosystems.NewPermissionDeniedError("")},
		{code: "SNYK-OS-PYTHON-0001", want: ecosystems.NewUnsupportedRequirementsFileError("")},
		{code: "SNYK-OS-PYTHON-0002", want: ecosystems.NewTooManyManifestFilesError("")},
		{code: "SNYK-OS-PYTHON-0003", want: ecosystems.NewFailedToApplyDependencyUpdatesError("")},
		{code: "SNYK-OS-PYTHON-0004", want: ecosystems.NewPythonPackageNotFoundError("")},
		{code: "SNYK-OS-PYTHON-0005", want: ecosystems.NewSyntaxIssuesError("")},
		{code: "SNYK-OS-PYTHON-0006", want: ecosystems.NewPipUnsupportedPythonVersionError("")},
		{code: "SNYK-OS-PYTHON-0007", want: ecosystems.NewPythonVersionConfictError("")},
		{code: "SNYK-OS-PYTHON-0008", want: ecosystems.NewPipNoMatchingPythonDistributionError("")},
		{code: "SNYK-OS-PYTHON-0009", want: ecosystems.NewInstallationFailureError("")},
		{code: "SNYK-OS-PYTHON-0010", want: ecosystems.NewPipenvUnsupportedPythonVersionError("")},
		{code: "SNYK-OS-PYTHON-0011", want: ecosystems.NewPipenvNoMatchingPythonDistributionError("")},
		{code: "SNYK-OS-PYTHON-0012", want: ecosystems.NewPythonDependenciesSpaceLimitExceededError("")},
		{code: "SNYK-OS-PYTHON-0013", want: ecosystems.NewPythonRequiredPackagesMissingError("")},
		{code: "SNYK-OS-PYTHON-0014", want: ecosystems.NewPythonFailedToWriteTempFilesError("")},
		{code: "SNYK-OS-RUBY-0001", want: ecosystems.NewCyclicDependencyDetectedError("")},
		{code: "SNYK-OS-RUBY-0002", want: ecosystems.NewGemNotFoundError("")},
		{code: "SNYK-OS-RUBY-0003", want: ecosystems.NewGemVersionConflictError("")},
		{code: "SNYK-OS-SETTINGS-0001", want: ecosystems.NewReachabilitySettingDisabledError("")},
		{code: "SNYK-OS-UV-0001", want: ecosystems.NewUvNoProjectRootError("")},
		{code: "SNYK-OSJVM-001", want: unmanaged.NewMavenSearchServiceUnavailableError("")},
		{code: "SNYK-OSJVM-002", want: unmanaged.NewSha1NotFoundError("")},
		{code: "SNYK-OSSI-1040", want: vulnerabilities.NewOrganizationNotWhitelistedError("")},
		{code: "SNYK-OSSI-1050", want: vulnerabilities.NewAuthorizationRequestFailureError("")},
		{code: "SNYK-OSSI-2010", want: vulnerabilities.NewInvalidPurlError("")},
		{code: "SNYK-OSSI-2011", want: vulnerabilities.NewNamespaceNotProvidedError("")},
		{code: "SNYK-OSSI-2020", want: vulnerabilities.NewUnsupportedEcosystemError("")},
		{code: "SNYK-OSSI-2021", want: vulnerabilities.NewMissingComponentError("")},
		{code: "SNYK-OSSI-2022", want: vulnerabilities.NewComponentNotSupportedError("")},
		{code: "SNYK-OSSI-2030", want: vulnerabilities.NewPackageNotFoundError("")},
		{code: "SNYK-OSSI-2031", want: vulnerabilities.NewVulnerabilityServiceUnavailableError("")},
		{code: "SNYK-OSSI-2032", want: vulnerabilities.NewVulnDBInvalidResponseError("")},
		{code: "SNYK-OSSI-2033", want: vulnerabilities.NewVulndbNextError("")},
		{code: "SNYK-OSSI-2040", want: vulnerabilities.NewInternalServerError("")},
		{code: "SNYK-OSSI-2041", want: vulnerabilities.NewInvalidPaginationParametersError("")},
		{code: "SNYK-OSSI-2042", want: vulnerabilities.NewTooManyPurlsError("")},
		{code: "SNYK-OSSI-2043", want: vulnerabilities.NewTooManyIssuesError("")},
		{code: "SNYK-OSSI-2044", want: vulnerabilities.NewUndefinedContainerDistroError("")},
		{code: "SNYK-OSSI-2045", want: vulnerabilities.NewUnsupportedDebianDistroError("")},
		{code: "SNYK-OSSI-2046", want: vulnerabilities.NewUndefinedContainerVendorError("")},
		{code: "SNYK-OSSI-2047", want: vulnerabilities.NewUnsupportedContainerVendorError("")},
		{code: "SNYK-OSSI-2048", want: vulnerabilities.NewUnsupportedAlpineDistroError("")},
		{code: "SNYK-OSSI-OSPI-1001", want: issues.NewInvalidRequestError("")},
		{code: "SNYK-OSSI-OSPI-1002", want: issues.NewInvalidResponseError("")},
		{code: "SNYK-OSSI-OSPI-2001", want: issues.NewDataTransformationError("")},
		{code: "SNYK-OSSI-OSPI-3001", want: issues.NewStorageFailureError("")},
		{code: "SNYK-OSSI-OSPI-4001", want: issues.NewInternalServerError("")},
		{code: "SNYK-OSSI-OSPSS-1001", want: snapshots.NewInvalidRequestError("")},
		{code: "SNYK-OSSI-OSPSS-1002", want: snapshots.NewInvalidResponseError("")},
		{code: "SNYK-OSSI-OSPSS-2001", want: snapshots.NewDataTransformationError("")},
		{code: "SNYK-OSSI-OSPSS-3001", want: snapshots.NewStorageFailureError("")},
		{code: "SNYK-OSSI-OSPSS-4001", want: snapshots.NewInternalServerError("")},
		{code: "SNYK-PACKAGES-0001", want: fix.NewUnsupportedEcosystemError("")},
		{code: "SNYK-PACKAGES-0003", want: fix.NewMetadataNotFoundError("")},
		{code: "SNYK-PACKAGES-0005", want: fix.NewNoMatureVersionsFoundError("")},
		{code: "SNYK-PACKAGES-0006", want: fix.NewVersionNotFoundError("")},
		{code: "SNYK-PACKAGES-0007", want: fix.NewAlreadyLatestVersionError("")},
		{code: "SNYK-PACKAGES-0008", want: fix.NewDowngradeVersionUnsupportedError("")},
		{code: "SNYK-PACKAGES-0009", want: fix.NewVersionParsingError("")},
		{code: "SNYK-POLICY-0001", want: policies.NewInvalidPolicyApplyError("")},
		{code: "SNYK-POLICY-0002", want: policies.NewInvalidPolicyFileError("")},
		{code: "SNYK-PR-CHECK-0001", want: prchecks.NewFailedToReadManifestError("")},
		{code: "SNYK-PR-CHECK-0002", want: prchecks.NewManifestNotFoundError("")},
		{code: "SNYK-PR-CHECK-0003", want: prchecks.NewThirdPartyRateLimitError("")},
		{code: "SNYK-PR-CHECK-0004", want: prchecks.NewOutOfSyncError("")},
		{code: "SNYK-PR-CHECK-0005", want: prchecks.NewFailedDeterminingProjectTargetError("")},
		{code: "SNYK-PR-CHECK-0006", want: prchecks.NewFailedToCompleteTestError("")},
		{code: "SNYK-PR-CHECK-0007", want: prchecks.NewFailedToFetchMergeCommitShaError("")},
		{code: "SNYK-PR-CHECK-0008", want: prchecks.NewMergeConflictError("")},
		{code: "SNYK-PR-CHECK-0009", want: prchecks.NewFailedToDetectIssuesError("")},
		{code: "SNYK-PR-CHECK-0010", want: prchecks.NewInvalidThirdPartyCredentialsError("")},
		{code: "SNYK-PR-CHECK-0011", want: prchecks.NewFailedToGenerateCommitStatusError("")},
		{code: "SNYK-PR-TEMPLATE-0001", want: fix.NewFailedToGetPullRequestAttributesError("")},
		{code: "SNYK-PR-TEMPLATE-0002", want: fix.NewPullRequestTemplateNotFoundError("")},
		{code: "SNYK-PR-TEMPLATE-0003", want: fix.NewFailedToCompilePrTemplateError("")},
		{code: "SNYK-PR-TEMPLATE-0004", want: fix.NewFailedToParsePullRequestAttributesError("")},
		{code: "SNYK-PR-TEMPLATE-0005", want: fix.NewFailedToLoadCompiledYamlError("")},
		{code: "SNYK-PR-TEMPLATE-0006", want: fix.NewFailedToGenerateHashError("")},
		{code: "SNYK-PR-TEMPLATE-0007", want: fix.NewFailedToCreatePRTemplateError("")},
		{code: "SNYK-PR-TEMPLATE-0008", want: fix.NewFailedToReadPRTemplateError("")},
		{code: "SNYK-PR-TEMPLATE-0009", want: fix.NewFailedToDeletePRTemplateError("")},
		{code: "SNYK-PR-TEMPLATE-0010", want: fix.NewPRTemplateInvalidPayloadError("")},
		{code: "SNYK-PR-TEMPLATE-0011", want: fix.NewFailedToLoadCompiledJSONError("")},
		{code: "SNYK-PR-TEMPLATE-0012", want: fix.NewFailedToRenderDefaultTemplateError("")},
		{code: "SNYK-RIFT-0001", want: rift.NewScanFailedError("")},
		{code: "SNYK-SBOM-0001", want: sbomtest.NewInternalError("")},
		{code: "SNYK-SBOM-0002", want: sbomtest.NewOrgIDMismatchError("")},
		{code: "SNYK-SBOM-0003", want: sbomtest.NewNotFoundError("")},
		{code: "SNYK-SBOM-0004", want: sbomtest.NewFailedTestError("")},
		{code: "SNYK-SBOM-0005", want: sbomtest.NewPendingTestError("")},
		{code: "SNYK-SBOM-0006", want: sbomtest.NewFormatUnknownError("")},
		{code: "SNYK-SBOM-0007", want: sbomtest.NewUnprocessableInputError("")},
		{code: "SNYK-SBOM-0008", want: sbomtest.NewFormatNotSupportedError("")},
		{code: "SNYK-SBOM-0009", want: sbomtest.NewConversionFailedError("")},
		{code: "SNYK-SBOM-0010", want: sbomtest.NewNoTestablePackagesError("")},
		{code: "SNYK-SC-REGPROXY-0001", want: supplychain.NewConfigurationDriftError("")},
		{code: "SNYK-SC-REGPROXY-0002", want: supplychain.NewConflictingConfigurationError("")},
		{code: "SNYK-SC-REGPROXY-0003", want: supplychain.NewRegistryProxySecretRejectedError("")},
		{code: "SNYK-SC-REGPROXY-0004", want: supplychain.NewRegistryProxyUnreachableError("")},
		{code: "SNYK-SC-REGPROXY-0005", want: supplychain.NewSupplyChainNotEnabledError("")},
		{code: "SNYK-SC-REGPROXY-0006", want: supplychain.NewConfigurationRefusedError("")},
		{code: "SNYK-SC-REGPROXY-0007", want: supplychain.NewConfigurationUnreadableError("")},
		{code: "SNYK-SCM-0001", want: scm.NewUnsupportedIntegrationTypeError("")},
		{code: "SNYK-SCM-0002", want: scm.NewRevisionNotResolvedError("")},
		{code: "SNYK-SCM-0003", want: scm.NewIntegrationAuthenticationFailedError("")},
		{code: "SNYK-SCM-0004", want: scm.NewIntegrationAuthorizationFailedError("")},
		{code: "SNYK-SCM-0005", want: scm.NewFilesLimitExceededError("")},
		{code: "SNYK-SCM-0006", want: scm.NewSizeLimitExceededError("")},
		{code: "SNYK-SCM-0010", want: scm.NewResourceNotFoundError("")},
		{code: "SNYK-SECRETS-0001", want: secrets.NewTestError("")},
		{code: "SNYK-SECRETS-0002", want: secrets.NewNotEnabledError("")},
		{code: "SNYK-SECRETS-0003", want: secrets.NewAnalysisError("")},
		{code: "SNYK-SECRETS-0004", want: secrets.NewGitHistoryPrerequisiteError("")},
		{code: "SNYK-TARGET-0001", want: target.NewTargetNotFoundError("")},
		{code: "SNYK-TARGET-0002", want: target.NewNoUniqueTargetFoundError("")},
		{code: "SNYK-UPLOAD-REVISION-0001", want: uploadrevision.NewUploadRevisionNotFoundError("")},
		{code: "SNYK-UPLOAD-REVISION-0002", want: uploadrevision.NewUploadRevisionSealedError("")},
		{code: "SNYK-UPLOAD-REVISION-0003", want: uploadrevision.NewFileTooLargeError("")},
		{code: "SNYK-UPLOAD-REVISION-0004", want: uploadrevision.NewTotalFilesSizeLimitExceededError("")},
		{code: "SNYK-UPLOAD-REVISION-0005", want: uploadrevision.NewFileCountLimitExceededError("")},
		{code: "SNYK-UPLOAD-REVISION-0006", want: uploadrevision.NewFilePathTooLongError("")},
		{code: "SNYK-UPLOAD-REVISION-0007", want: uploadrevision.NewPopulateRequestLimitExceededError("")},
		{code: "SNYK-UPLOAD-REVISION-0008", want: uploadrevision.NewTotalUploadRevisionFileCountLimitExceededError("")},
		{code: "SNYK-UPLOAD-REVISION-0009", want: uploadrevision.NewTotalUploadRevisionSizeLimitExceededError("")},
		{code: "SNYK-UPLOAD-REVISION-0010", want: uploadrevision.NewUploadRevisionIdMismatchError("")},
		{code: "SNYK-UPLOAD-REVISION-0011", want: uploadrevision.NewMultipartFieldNameMissingError("")},
		{code: "SNYK-UPLOAD-REVISION-0012", want: uploadrevision.NewUploadRevisionUnsealedError("")},
		{code: "SNYK-WS-9007", want: workspace.NewInvalidRepositoryUriError("")},
		{code: "SNYK-WS-9008", want: workspace.NewRepositoryUriIntegrationMismatchError("")},
		{code: "SNYK-WS-9009", want: workspace.NewRepositoryInputIntegrationMismatchError("")},
	}

	if len(tests) == 0 {
		t.Fatal("no error codes generated into the catalog lookup — this test asserts nothing without them")
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got, ok := catalog.ByCode(tt.code)
			if !ok {
				t.Fatalf("ByCode(%q) ok = false, want true", tt.code)
			}
			if got.ID == "" {
				t.Errorf("ByCode(%q) returned an error without an ID", tt.code)
			}
			// IDs are generated per call, so they are the only field expected to differ.
			got.ID, tt.want.ID = "", ""
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ByCode(%q) = %+v, want %+v", tt.code, got, tt.want)
			}
			if got.Detail != "" {
				t.Errorf("ByCode(%q) Detail = %q, want empty", tt.code, got.Detail)
			}
		})
	}
}

func TestByCode_UnknownCode(t *testing.T) {
	got, ok := catalog.ByCode("SNYK-DOES-NOT-EXIST")
	if ok {
		t.Errorf("ByCode(unknown code) ok = true, want false")
	}
	if !reflect.DeepEqual(got, snyk_errors.Error{}) {
		t.Errorf("ByCode(unknown code) = %+v, want the zero Error", got)
	}
}

func TestByCode_EmptyString(t *testing.T) {
	if _, ok := catalog.ByCode(""); ok {
		t.Errorf(`ByCode("") ok = true, want false`)
	}
}
