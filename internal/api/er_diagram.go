package api

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Pranay-Narang/statter/internal/schema"
)

// ERDiagram represents the complete ER diagram
type ERDiagram struct {
	Nodes         []ERNode              `json:"nodes"`
	Relationships []schema.Relationship `json:"relationships"`
	TotalTables   int                   `json:"total_tables"`
	Limited       bool                  `json:"limited"`
}

// ERNode represents a table/view in the ER diagram
type ERNode struct {
	Schema       string     `json:"schema"`
	Name         string     `json:"name"`
	Type         string     `json:"type"`
	Columns      []ERColumn `json:"columns"`
	TotalColumns int        `json:"total_columns"`
	RowCount     int64      `json:"row_count"`
	Size         string     `json:"size"`
	SizeBytes    int64      `json:"size_bytes"`
}

// ERColumn represents a column in ER diagram (simplified)
type ERColumn struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	IsPrimaryKey bool   `json:"is_primary_key"`
	IsForeignKey bool   `json:"is_foreign_key"`
	IsIndexed    bool   `json:"is_indexed"`
	IsUnique     bool   `json:"is_unique"`
}

// GenerateERDiagram generates the complete ER diagram
func GenerateERDiagram(ctx context.Context, pool *pgxpool.Pool) (*ERDiagram, error) {
	// Get all tables
	tables, err := schema.ListTables(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}

	// Get all views
	views, err := schema.GetViews(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("failed to list views: %w", err)
	}

	// Combine tables and views
	allTables := append(tables, views...)
	totalTables := len(allTables)
	limited := false

	// Limit to 300 nodes for performance
	if len(allTables) > 300 {
		allTables = allTables[:300]
		limited = true
	}

	// Build ER nodes
	nodes := make([]ERNode, 0, len(allTables))
	for _, table := range allTables {
		node, err := buildERNode(ctx, pool, table)
		if err != nil {
			// Log error but continue
			continue
		}
		nodes = append(nodes, node)
	}

	// Get all relationships
	relationships, err := schema.GetAllRelationships(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships: %w", err)
	}

	diagram := &ERDiagram{
		Nodes:         nodes,
		Relationships: relationships,
		TotalTables:   totalTables,
		Limited:       limited,
	}

	return diagram, nil
}

// buildERNode builds an ER node for a table
func buildERNode(ctx context.Context, pool *pgxpool.Pool, table schema.Table) (ERNode, error) {
	// Get columns (limit to first 7 for ER diagram)
	columns, err := schema.GetTableColumns(ctx, pool, table.Schema, table.Name)
	if err != nil {
		return ERNode{}, err
	}

	totalColumns := len(columns)
	displayColumns := columns
	if len(columns) > 7 {
		displayColumns = columns[:7]
	}

	// Convert to ER columns
	erColumns := make([]ERColumn, len(displayColumns))
	for i, col := range displayColumns {
		erColumns[i] = ERColumn{
			Name:         col.Name,
			DataType:     col.DataType,
			IsPrimaryKey: col.IsPrimaryKey,
			IsForeignKey: col.IsForeignKey,
			IsIndexed:    col.IsIndexed,
			IsUnique:     col.IsUnique,
		}
	}

	node := ERNode{
		Schema:       table.Schema,
		Name:         table.Name,
		Type:         table.Type,
		Columns:      erColumns,
		TotalColumns: totalColumns,
		RowCount:     table.EstimatedRows,
		Size:         table.TotalSize,
		SizeBytes:    table.TotalSizeBytes,
	}

	return node, nil
}
