package view

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

func RenderHeadlessSummary(env string, flows []Flow, elapsedTime time.Duration, verbose bool) string {
	var passed, failed int

	for _, f := range flows {
		if f.OK() {
			passed++
		} else {
			failed++
		}
	}

	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("69")).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("230")).
		Background(lipgloss.Color("62")).
		Padding(0, 1)

	passBadge := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("42")).
		Render(fmt.Sprintf("PASS: %d", passed))

	failStyle := lipgloss.NewStyle().Bold(true)
	if failed > 0 {
		failStyle = failStyle.Foreground(lipgloss.Color("196"))
	} else {
		failStyle = failStyle.Foreground(lipgloss.Color("245"))
	}
	failBadge := failStyle.Render(fmt.Sprintf("FAIL: %d", failed))

	metaLine := lipgloss.NewStyle().
		Foreground(lipgloss.Color("246")).
		Render(fmt.Sprintf("Env: %s  |  Total: %d", env, len(flows)))

	header := titleStyle.Render("HEADLESS RUN SUMMARY") + "\n" +
		metaLine + "\n" +
		passBadge + "   " + failBadge

	if failed == 0 {
		return cardStyle.Render(header) + "\n"
	}

	if !verbose {
		hint := lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			Render("Run with -v / --verbose to inspect failure details.")
		return cardStyle.Render(header+"\n\n"+hint) + "\n"
	}

	var failRows []string
	for _, f := range flows {
		if f.OK() {
			continue
		}

		label := f.Req.Title
		if label == "" {
			label = f.Req.Name
		}

		icon := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true).Render("✗")
		nameCol := lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%-18s", label))
		statusCol := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true).Render(fmt.Sprintf("%d", f.Res.Status))

		reason := ""
		if f.Res.Err != nil {
			reason = lipgloss.NewStyle().Foreground(lipgloss.Color("210")).Render(" — " + f.Res.Err.Error())
		} else if len(f.Res.Data) > 0 {
			reason = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(" — " + string(f.Res.Data))
		}

		failRows = append(failRows, fmt.Sprintf("%s %s  %-6s%s", icon, nameCol, statusCol, reason))
	}

	divider := lipgloss.NewStyle().
		Foreground(lipgloss.Color("238")).
		Render(strings.Repeat("─", 56))

	body := header + "\n" + divider + "\n" + strings.Join(failRows, "\n")
	return cardStyle.Render(body) + "\n"
}
