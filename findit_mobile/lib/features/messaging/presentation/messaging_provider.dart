import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/providers/core_providers.dart';
import '../data/messaging_repository.dart';
import '../domain/message_models.dart';

final messagingRepositoryProvider = Provider<MessagingRepository>((ref) {
  return MessagingRepository(ref.watch(apiClientProvider));
});

class ChatThreadArgs {
  const ChatThreadArgs({required this.itemId, this.partnerId});

  final String itemId;
  final String? partnerId;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is ChatThreadArgs &&
          runtimeType == other.runtimeType &&
          itemId == other.itemId &&
          partnerId == other.partnerId;

  @override
  int get hashCode => Object.hash(itemId, partnerId);
}

final chatMessagesProvider =
    FutureProvider.family<List<MessageModel>, ChatThreadArgs>((ref, args) async {
  return ref.watch(messagingRepositoryProvider).getMessages(
        itemId: args.itemId,
        partnerId: args.partnerId,
      );
});

final notificationsProvider =
    FutureProvider<NotificationListResponse>((ref) async {
  return ref.watch(messagingRepositoryProvider).getNotifications();
});
