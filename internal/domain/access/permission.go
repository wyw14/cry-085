package access

type ResourcePermission struct {
	OrganizationID string
	RepositoryID   string
	ActorID        string
	Action         string
}

func CheckResource(org Organization, permission ResourcePermission) error {
	if permission.OrganizationID != org.ID || permission.ActorID == "" || !org.Can(permission.ActorID, permission.Action) {
		return ErrUnauthorized
	}
	return nil
}
