import '../../../core/network/api_client.dart';
import '../domain/message_models.dart';

class MessagingRepository {
  MessagingRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<MessageModel> sendMessage({
    required String itemId,
    String? receiverId,
    required String content,
  }) async {
    final payload = <String, dynamic>{'content': content.trim()};
    if (receiverId != null && receiverId.isNotEmpty) {
      payload['receiver_id'] = receiverId;
    }
    final json = await _apiClient.post(
      '/items/$itemId/messages',
      body: payload,
    ) as Map<String, dynamic>;
    return MessageModel.fromJson(json);
  }

  Future<List<MessageModel>> getMessages({
    required String itemId,
    String? partnerId,
  }) async {
    final params = <String, String>{};
    if (partnerId != null && partnerId.isNotEmpty) {
      params['partner_id'] = partnerId;
    }
    final data = await _apiClient.get(
      '/items/$itemId/messages',
      queryParams: params,
    ) as List<dynamic>;
    return data
        .whereType<Map<String, dynamic>>()
        .map(MessageModel.fromJson)
        .toList();
  }

  Future<NotificationListResponse> getNotifications({int limit = 50}) async {
    final json = await _apiClient.get(
      '/notifications',
      queryParams: {'limit': limit.toString()},
    ) as Map<String, dynamic>;
    return NotificationListResponse.fromJson(json);
  }

  Future<void> markNotificationRead(String id) async {
    await _apiClient.patch('/notifications/$id/read');
  }

  Future<void> markAllNotificationsRead() async {
    await _apiClient.patch('/notifications/read-all');
  }
}
