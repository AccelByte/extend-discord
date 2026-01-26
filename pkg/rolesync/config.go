// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package rolesync

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// ComparisonOperator defines the comparison operation for statistics-based role mapping.
type ComparisonOperator string

const (
	OperatorGTE ComparisonOperator = "gte" // >=
	OperatorGT  ComparisonOperator = "gt"  // >
	OperatorLTE ComparisonOperator = "lte" // <=
	OperatorLT  ComparisonOperator = "lt"  // <
	OperatorEQ  ComparisonOperator = "eq"  // =
)

// ValidOperators is the list of valid comparison operators.
var ValidOperators = []ComparisonOperator{OperatorGTE, OperatorGT, OperatorLTE, OperatorLT, OperatorEQ}

// IsValidOperator checks if the operator is valid.
func IsValidOperator(op ComparisonOperator) bool {
	for _, valid := range ValidOperators {
		if op == valid {
			return true
		}
	}
	return false
}

// OperatorSymbol returns the symbol for display.
func (op ComparisonOperator) Symbol() string {
	switch op {
	case OperatorGTE:
		return ">="
	case OperatorGT:
		return ">"
	case OperatorLTE:
		return "<="
	case OperatorLT:
		return "<"
	case OperatorEQ:
		return "="
	default:
		return string(op)
	}
}

// StatisticsRoleMapping defines a mapping from a statistic condition to Discord roles.
type StatisticsRoleMapping struct {
	ID           string             `json:"id"`
	StatCode     string             `json:"stat_code"`
	Operator     ComparisonOperator `json:"operator"`
	Threshold    float64            `json:"threshold"`
	DiscordRoles []string           `json:"discord_roles"`
	Enabled      bool               `json:"enabled"`
}

// GenerateMappingID generates a unique ID for a statistics role mapping.
func GenerateMappingID(statCode string, operator ComparisonOperator, threshold float64) string {
	input := fmt.Sprintf("%s:%s:%.6f", statCode, operator, threshold)
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:8]) // Use first 8 bytes (16 hex chars)
}

// StatisticsRoleMappingConfig holds the configuration for statistics-based role mapping.
type StatisticsRoleMappingConfig struct {
	Namespace      string
	GuildID        string
	Mappings       []StatisticsRoleMapping
	managedRoleIDs map[string]struct{}
}

// NewStatisticsConfigFromData creates a new StatisticsRoleMappingConfig from data.
func NewStatisticsConfigFromData(namespace, guildID string, mappings []StatisticsRoleMapping) (*StatisticsRoleMappingConfig, error) {
	if namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if guildID == "" {
		return nil, fmt.Errorf("guildID is required")
	}

	config := &StatisticsRoleMappingConfig{
		Namespace:      namespace,
		GuildID:        guildID,
		Mappings:       make([]StatisticsRoleMapping, 0, len(mappings)),
		managedRoleIDs: make(map[string]struct{}),
	}

	seenIDs := make(map[string]struct{})
	for index, mapping := range mappings {
		if mapping.StatCode == "" {
			return nil, fmt.Errorf("mapping[%d] stat_code is required", index)
		}
		if !IsValidOperator(mapping.Operator) {
			return nil, fmt.Errorf("mapping[%d] invalid operator: %s", index, mapping.Operator)
		}
		if len(mapping.DiscordRoles) == 0 {
			return nil, fmt.Errorf("mapping[%d] discord_roles must not be empty", index)
		}

		for _, roleID := range mapping.DiscordRoles {
			if roleID == "" {
				return nil, fmt.Errorf("mapping[%d] discord_roles contains empty role id", index)
			}
		}

		// Generate ID if not present
		mappingWithID := mapping
		if mappingWithID.ID == "" {
			mappingWithID.ID = GenerateMappingID(mapping.StatCode, mapping.Operator, mapping.Threshold)
		}

		if _, exists := seenIDs[mappingWithID.ID]; exists {
			return nil, fmt.Errorf("mapping[%d] duplicate ID: %s", index, mappingWithID.ID)
		}
		seenIDs[mappingWithID.ID] = struct{}{}

		config.Mappings = append(config.Mappings, mappingWithID)
		for _, roleID := range mapping.DiscordRoles {
			config.managedRoleIDs[roleID] = struct{}{}
		}
	}

	return config, nil
}

// ExpectedRoles returns the Discord roles a user should have based on their stats.
func (c *StatisticsRoleMappingConfig) ExpectedRoles(userStats map[string]float64) []string {
	if c == nil {
		return nil
	}

	roles := make(map[string]struct{})
	for _, mapping := range c.Mappings {
		if !mapping.Enabled {
			continue
		}

		statValue, exists := userStats[mapping.StatCode]
		if !exists {
			continue
		}

		if c.evaluateCondition(statValue, mapping.Operator, mapping.Threshold) {
			for _, roleID := range mapping.DiscordRoles {
				roles[roleID] = struct{}{}
			}
		}
	}

	result := make([]string, 0, len(roles))
	for roleID := range roles {
		result = append(result, roleID)
	}

	return result
}

// evaluateCondition checks if the value meets the condition.
func (c *StatisticsRoleMappingConfig) evaluateCondition(value float64, op ComparisonOperator, threshold float64) bool {
	switch op {
	case OperatorGTE:
		return value >= threshold
	case OperatorGT:
		return value > threshold
	case OperatorLTE:
		return value <= threshold
	case OperatorLT:
		return value < threshold
	case OperatorEQ:
		return value == threshold
	default:
		return false
	}
}

// ManagedRoleIDs returns a copy of the managed role IDs.
func (c *StatisticsRoleMappingConfig) ManagedRoleIDs() map[string]struct{} {
	if c == nil {
		return make(map[string]struct{})
	}

	managed := make(map[string]struct{}, len(c.managedRoleIDs))
	for roleID := range c.managedRoleIDs {
		managed[roleID] = struct{}{}
	}

	return managed
}

// GetRequiredStatCodes returns a list of unique stat codes needed for evaluation.
func (c *StatisticsRoleMappingConfig) GetRequiredStatCodes() []string {
	if c == nil {
		return nil
	}

	statCodes := make(map[string]struct{})
	for _, mapping := range c.Mappings {
		if mapping.Enabled {
			statCodes[mapping.StatCode] = struct{}{}
		}
	}

	result := make([]string, 0, len(statCodes))
	for code := range statCodes {
		result = append(result, code)
	}

	return result
}

type EntitlementRoleMappingConfig struct {
	Namespace      string
	GuildID        string
	Mappings       []EntitlementRoleMapping
	mappingBySKU   map[string][]string
	managedRoleIDs map[string]struct{}
}

type EntitlementRoleMapping struct {
	EntitlementSKU string   `json:"entitlement_sku"`
	DiscordRoles   []string `json:"discord_roles"`
	Enabled        bool     `json:"enabled"`
}

func (c *EntitlementRoleMappingConfig) ExpectedRoles(entitlementSKUs []string) []string {
	roles := make(map[string]struct{})
	for _, sku := range entitlementSKUs {
		mappedRoles := c.mappingBySKU[sku]
		for _, roleID := range mappedRoles {
			roles[roleID] = struct{}{}
		}
	}

	result := make([]string, 0, len(roles))
	for roleID := range roles {
		result = append(result, roleID)
	}

	return result
}

func (c *EntitlementRoleMappingConfig) ManagedRoleIDs() map[string]struct{} {
	managed := make(map[string]struct{}, len(c.managedRoleIDs))
	for roleID := range c.managedRoleIDs {
		managed[roleID] = struct{}{}
	}

	return managed
}

func NewConfigFromData(namespace, guildID string, mappings []EntitlementRoleMapping) (*EntitlementRoleMappingConfig, error) {
	if namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if guildID == "" {
		return nil, fmt.Errorf("guildID is required")
	}

	config := &EntitlementRoleMappingConfig{
		Namespace:      namespace,
		GuildID:        guildID,
		Mappings:       make([]EntitlementRoleMapping, 0, len(mappings)),
		mappingBySKU:   make(map[string][]string),
		managedRoleIDs: make(map[string]struct{}),
	}

	seenSKU := make(map[string]struct{})
	for index, mapping := range mappings {
		if mapping.EntitlementSKU == "" {
			return nil, fmt.Errorf("mapping[%d] entitlement_sku is required", index)
		}
		if _, exists := seenSKU[mapping.EntitlementSKU]; exists {
			return nil, fmt.Errorf("mapping[%d] entitlement_sku must be unique", index)
		}
		seenSKU[mapping.EntitlementSKU] = struct{}{}
		if len(mapping.DiscordRoles) == 0 {
			return nil, fmt.Errorf("mapping[%d] discord_roles must not be empty", index)
		}

		for _, roleID := range mapping.DiscordRoles {
			if roleID == "" {
				return nil, fmt.Errorf("mapping[%d] discord_roles contains empty role id", index)
			}
		}

		config.Mappings = append(config.Mappings, mapping)
		for _, roleID := range mapping.DiscordRoles {
			config.managedRoleIDs[roleID] = struct{}{}
		}
		if mapping.Enabled {
			config.mappingBySKU[mapping.EntitlementSKU] = append([]string{}, mapping.DiscordRoles...)
		}
	}

	return config, nil
}
