// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package classroom contains the boilerplate v2 endpoints for the classroom API group.
package classroom

import (
	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the classroom API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/assignments/{assignment_id}", Endpoints: []string{"classroom.getAnAssignment"}},
	{Method: "GET", Path: "/assignments/{assignment_id}/accepted_assignments", Endpoints: []string{"classroom.listAcceptedAssignmentsForAnAssignment"}},
	{Method: "GET", Path: "/assignments/{assignment_id}/grades", Endpoints: []string{"classroom.getAssignmentGrades"}},
	{Method: "GET", Path: "/classrooms", Endpoints: []string{"classroom.listClassrooms"}},
	{Method: "GET", Path: "/classrooms/{classroom_id}", Endpoints: []string{"classroom.getAClassroom"}},
	{Method: "GET", Path: "/classrooms/{classroom_id}/assignments", Endpoints: []string{"classroom.listAssignmentsForAClassroom"}},
}

// Register adds the classroom API group routes to the router.
func Register(m *web.Router) {
	shared.Register(m, Routes)
}
