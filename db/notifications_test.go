package db

import (
	"testing"
	"time"
)

func TestNotificationModel(t *testing.T) {
	// Initialize a test notification
	notification := &Notification{
		UserID:    1,
		Type:      "payment_completed",
		Title:     "Payment Completed",
		Message:   "Your payment has been completed successfully.",
		BountyID:  new(int),
		Status:    "unread",
		CreatedAt: time.Now(),
	}
	*notification.BountyID = 101

	// Create a new notification
	err := notification.CreateNotification(notification)
	if err != nil {
		t.Errorf("Error creating notification: %v", err)
	}

	// Get notification by ID
	retrievedNotification, err := notification.GetNotificationByID(notification.ID)
	if err != nil {
		t.Errorf("Error retrieving notification: %v", err)
	}

	// Verify notification details
	if retrievedNotification.UserID != notification.UserID {
		t.Errorf("Expected user ID %d, got %d", notification.UserID, retrievedNotification.UserID)
	}
	if retrievedNotification.Type != notification.Type {
		t.Errorf("Expected type %s, got %s", notification.Type, retrievedNotification.Type)
	}
	if retrievedNotification.Title != notification.Title {
		t.Errorf("Expected title %s, got %s", notification.Title, retrievedNotification.Title)
	}
	if retrievedNotification.Message != notification.Message {
		t.Errorf("Expected message %s, got %s", notification.Message, retrievedNotification.Message)
	}
	if retrievedNotification.BountyID == nil || *retrievedNotification.BountyID != *notification.BountyID {
		t.Errorf("Expected bounty ID %d, got %v", *notification.BountyID, retrievedNotification.BountyID)
	}
	if retrievedNotification.Status != notification.Status {
		t.Errorf("Expected status %s, got %s", notification.Status, retrievedNotification.Status)
	}

	// Update notification status
	newStatus := "read"
	err = notification.UpdateNotificationStatus(notification.ID, newStatus)
	if err != nil {
		t.Errorf("Error updating notification status: %v", err)
	}

	// Get updated notification
	updatedNotification, err := notification.GetNotificationByID(notification.ID)
	if err != nil {
		t.Errorf("Error retrieving updated notification: %v", err)
	}

	// Verify updated status
	if updatedNotification.Status != newStatus {
		t.Errorf("Expected status %s, got %s", newStatus, updatedNotification.Status)
	}

	// Get notifications by user ID
	notifications, err := notification.GetNotificationsByUserID(notification.UserID)
	if err != nil {
		t.Errorf("Error retrieving notifications by user ID: %v", err)
	}

	// Verify at least one notification exists
	if len(notifications) == 0 {
		t.Error("Expected at least one notification for user")
	}
}
