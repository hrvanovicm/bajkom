package shared

type Role string

const (
	RoleAdmin Role = "Admin"
)

type Permission string

const (
	PermEventsList             Permission = "events.list"
	PermEventsRead             Permission = "events.read"
	PermEventsCreate           Permission = "events.create"
	PermEventsUpdate           Permission = "events.update"
	PermEventsDelete           Permission = "events.delete"
	PermEventsCancel           Permission = "events.cancel"
	PermEventsRecommended      Permission = "events.recommended"
	PermEventsMediaList        Permission = "events.media.list"
	PermEventsMediaAdd         Permission = "events.media.add"
	PermEventsMediaRemove      Permission = "events.media.remove"
	PermEventsMediaThumbnail   Permission = "events.media.thumbnail"
	PermEventsGpxAttach        Permission = "events.gpx.attach"
	PermEventsGpxRead          Permission = "events.gpx.read"
	PermEventsGpxRemove        Permission = "events.gpx.remove"
	PermSearchRead             Permission = "search.read"
	PermMediaUpload            Permission = "media.upload"
	PermMediaRead              Permission = "media.read"
	PermMediaDelete            Permission = "media.delete"
	PermUserLocationWrite      Permission = "user.location.write"
	PermUserLocationRead       Permission = "user.location.read"
	PermUserLocationDelete     Permission = "user.location.delete"
	PermNotificationsSubscribe Permission = "notifications.subscribe"
	PermNotificationsUnsub     Permission = "notifications.unsubscribe"
	PermNotificationsList      Permission = "notifications.list"
	PermNotificationsRead      Permission = "notifications.read"
	PermNotificationsMarkRead  Permission = "notifications.mark_read"
	PermDevicesRegister        Permission = "devices.register"
	PermAnnouncementsSend      Permission = "announcements.send"
	PermAuthToken              Permission = "auth.token"
	PermAuthMe                 Permission = "auth.me"
)

var AllPermissions = []Permission{
	PermEventsList,
	PermEventsRead,
	PermEventsCreate,
	PermEventsUpdate,
	PermEventsDelete,
	PermEventsCancel,
	PermEventsRecommended,
	PermEventsMediaList,
	PermEventsMediaAdd,
	PermEventsMediaRemove,
	PermEventsMediaThumbnail,
	PermEventsGpxAttach,
	PermEventsGpxRead,
	PermEventsGpxRemove,
	PermSearchRead,
	PermMediaUpload,
	PermMediaRead,
	PermMediaDelete,
	PermUserLocationWrite,
	PermUserLocationRead,
	PermUserLocationDelete,
	PermNotificationsSubscribe,
	PermNotificationsUnsub,
	PermNotificationsList,
	PermNotificationsRead,
	PermNotificationsMarkRead,
	PermDevicesRegister,
	PermAnnouncementsSend,
	PermAuthToken,
	PermAuthMe,
}

type Claims struct {
	Subject     string
	Username    string
	Email       string
	RealmRoles  []Role
	Permissions []Permission
	Raw         map[string]any
}

func (c *Claims) HasPermission(perm Permission) bool {
	if c == nil {
		return false
	}
	for _, role := range c.RealmRoles {
		if role == RoleAdmin {
			return true
		}
	}
	for _, p := range c.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

func (c *Claims) HasRole(role Role) bool {
	if c == nil {
		return false
	}
	for _, r := range c.RealmRoles {
		if r == role {
			return true
		}
	}
	return false
}

func HasPermission(claims *Claims, perm Permission) bool {
	return claims.HasPermission(perm)
}
