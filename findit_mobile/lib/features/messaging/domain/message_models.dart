class MessageModel {
  const MessageModel({
    required this.id,
    required this.itemId,
    required this.senderId,
    required this.receiverId,
    required this.content,
    required this.isRead,
    required this.createdAt,
    this.senderName,
    this.receiverName,
  });

  final String id;
  final String itemId;
  final String senderId;
  final String receiverId;
  final String? senderName;
  final String? receiverName;
  final String content;
  final bool isRead;
  final DateTime createdAt;

  factory MessageModel.fromJson(Map<String, dynamic> json) {
    return MessageModel(
      id: json['id']?.toString() ?? '',
      itemId: json['item_id']?.toString() ?? '',
      senderId: json['sender_id']?.toString() ?? '',
      receiverId: json['receiver_id']?.toString() ?? '',
      senderName: json['sender_name']?.toString(),
      receiverName: json['receiver_name']?.toString(),
      content: json['content']?.toString() ?? '',
      isRead: json['is_read'] == true,
      createdAt:
          DateTime.tryParse(json['created_at']?.toString() ?? '') ?? DateTime.now(),
    );
  }
}

class NotificationModel {
  const NotificationModel({
    required this.id,
    required this.userId,
    required this.type,
    required this.title,
    required this.content,
    required this.isRead,
    required this.createdAt,
    this.referenceId,
  });

  final String id;
  final String userId;
  final String type;
  final String title;
  final String content;
  final String? referenceId;
  final bool isRead;
  final DateTime createdAt;

  factory NotificationModel.fromJson(Map<String, dynamic> json) {
    return NotificationModel(
      id: json['id']?.toString() ?? '',
      userId: json['user_id']?.toString() ?? '',
      type: json['type']?.toString() ?? '',
      title: json['title']?.toString() ?? '',
      content: json['content']?.toString() ?? '',
      referenceId: json['reference_id']?.toString(),
      isRead: json['is_read'] == true,
      createdAt:
          DateTime.tryParse(json['created_at']?.toString() ?? '') ?? DateTime.now(),
    );
  }
}

class NotificationListResponse {
  const NotificationListResponse({
    required this.notifications,
    required this.unreadCount,
  });

  final List<NotificationModel> notifications;
  final int unreadCount;

  factory NotificationListResponse.fromJson(Map<String, dynamic> json) {
    final raw = json['notifications'] as List<dynamic>? ?? const [];
    return NotificationListResponse(
      notifications: raw
          .whereType<Map<String, dynamic>>()
          .map(NotificationModel.fromJson)
          .toList(),
      unreadCount: (json['unread_count'] as num?)?.toInt() ?? 0,
    );
  }
}
