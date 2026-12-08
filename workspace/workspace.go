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

// Package workspace contains errors related to the namespace Workspace
// of the Error Catalog.
package workspace

import (
  "github.com/snyk/error-catalog-golang-public/snyk_errors"
  "github.com/google/uuid"
)
// NewInvalidRepositoryUriError displays errors with the following description:
// The repository URI is invalid. Provide a repository URL without query parameters, fragments, embedded credentials, or empty path segments.
func NewInvalidRepositoryUriError(detail string, options ...snyk_errors.Option) snyk_errors.Error {
  err := snyk_errors.Error{
    ID:         uuid.NewString(),
    Type:       "https://docs.snyk.io/scan-with-snyk/error-catalog#snyk-ws-9007",
    Title:      "Invalid repository URI",
    Description: "The repository URI is invalid. Provide a repository URL without query parameters, fragments, embedded credentials, or empty path segments.",
    StatusCode: 400,
    ErrorCode:  "SNYK-WS-9007",
    Classification: "ACTIONABLE",
    Links: []string{},
    Level:  "error",
    Detail: detail,
  }

  for _, option := range options {
    option(&err)
  }

  return err
}

// NewRepositoryUriIntegrationMismatchError displays errors with the following description:
// The repository URI does not match the integration base URL. Provide a repository URL hosted under the selected integration base URL, or select the proper integration for this repository.
func NewRepositoryUriIntegrationMismatchError(detail string, options ...snyk_errors.Option) snyk_errors.Error {
  err := snyk_errors.Error{
    ID:         uuid.NewString(),
    Type:       "https://docs.snyk.io/scan-with-snyk/error-catalog#snyk-ws-9008",
    Title:      "Repository URI does not match integration",
    Description: "The repository URI does not match the integration base URL. Provide a repository URL hosted under the selected integration base URL, or select the proper integration for this repository.",
    StatusCode: 400,
    ErrorCode:  "SNYK-WS-9008",
    Classification: "ACTIONABLE",
    Links: []string{},
    Level:  "error",
    Detail: detail,
  }

  for _, option := range options {
    option(&err)
  }

  return err
}

// NewRepositoryInputIntegrationMismatchError displays errors with the following description:
// The selected integration does not support this operation using a repository URL. Provide an existing target ID or select an integration that supports repository URL input.
func NewRepositoryInputIntegrationMismatchError(detail string, options ...snyk_errors.Option) snyk_errors.Error {
  err := snyk_errors.Error{
    ID:         uuid.NewString(),
    Type:       "https://docs.snyk.io/scan-with-snyk/error-catalog#snyk-ws-9009",
    Title:      "Repository input is not supported by the selected integration",
    Description: "The selected integration does not support this operation using a repository URL. Provide an existing target ID or select an integration that supports repository URL input.",
    StatusCode: 400,
    ErrorCode:  "SNYK-WS-9009",
    Classification: "UNSUPPORTED",
    Links: []string{},
    Level:  "error",
    Detail: detail,
  }

  for _, option := range options {
    option(&err)
  }

  return err
}
