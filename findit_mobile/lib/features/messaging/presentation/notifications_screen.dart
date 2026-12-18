import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../../core/theme/app_theme.dart';
import 'messaging_provider.dart';

class NotificationsScreen extends ConsumerWidget {
  const NotificationsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final notifsAsync = ref.watch(notificationsProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Notifications'),
        bottom: const PreferredSize(
          preferredSize: Size.fromHeight(1),
          child: Divider(height: 1),
        ),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 8),
            child: TextButton.icon(
              onPressed: () async {
                await ref
                    .read(messagingRepositoryProvider)
                    .markAllNotificationsRead();
                ref.invalidate(notificationsProvider);
              },
              icon: const Icon(Icons.done_all_rounded, size: 18),
              label: const Text('Mark all read'),
            ),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async => ref.invalidate(notificationsProvider),
        child: notifsAsync.when(
          data: (data) {
            if (data.notifications.isEmpty) {
              return ListView(
                children: const [
                  SizedBox(height: 80),
                  AppEmptyState(
                    icon: Icons.notifications_none_rounded,
                    title: 'You are all caught up!',
                    subtitle:
                        'New claim updates and messages will appear here.',
                  ),
                ],
              );
            }

            return ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: data.notifications.length,
              separatorBuilder: (_, _) => const SizedBox(height: 10),
              itemBuilder: (context, index) {
                final notif = data.notifications[index];
                return ResponsiveCenter(
                  maxWidth: 760,
                  child: Card(
                    color: notif.isRead ? Colors.white : AppTheme.primarySoft,
                    child: ListTile(
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: 16,
                        vertical: 8,
                      ),
                      leading: CircleAvatar(
                        backgroundColor: notif.isRead
                            ? const Color(0xFFF1F5F9)
                            : Colors.white,
                        child: Icon(
                          _iconForType(notif.type),
                          color: notif.isRead
                              ? AppTheme.mutedColor
                              : AppTheme.primaryColor,
                        ),
                      ),
                      title: Row(
                        children: [
                          Expanded(
                            child: Text(
                              notif.title,
                              style: TextStyle(
                                fontWeight: notif.isRead
                                    ? FontWeight.w600
                                    : FontWeight.w800,
                                color: AppTheme.inkColor,
                              ),
                            ),
                          ),
                          if (!notif.isRead)
                            Container(
                              width: 8,
                              height: 8,
                              decoration: const BoxDecoration(
                                color: AppTheme.accentColor,
                                shape: BoxShape.circle,
                              ),
                            ),
                        ],
                      ),
                      subtitle: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const SizedBox(height: 4),
                          Text(
                            notif.content,
                            style: const TextStyle(color: AppTheme.bodyColor),
                          ),
                          const SizedBox(height: 6),
                          Text(
                            DateFormat.yMMMd()
                                .add_jm()
                                .format(notif.createdAt.toLocal()),
                            style: const TextStyle(
                              fontSize: 11,
                              color: AppTheme.mutedColor,
                            ),
                          ),
                        ],
                      ),
                      onTap: () async {
                        if (!notif.isRead) {
                          await ref
                              .read(messagingRepositoryProvider)
                              .markNotificationRead(notif.id);
                          ref.invalidate(notificationsProvider);
                        }
                        if (notif.referenceId != null &&
                            notif.referenceId!.isNotEmpty &&
                            context.mounted) {
                          context.push('/items/${notif.referenceId}');
                        }
                      },
                    ),
                  ),
                );
              },
            );
          },
          loading: () => const Center(child: CircularProgressIndicator()),
          error: (err, _) => AppEmptyState(
            icon: Icons.error_outline_rounded,
            title: 'Could not load notifications',
            subtitle: err.toString(),
          ),
        ),
      ),
    );
  }

  IconData _iconForType(String type) {
    switch (type) {
      case 'CLAIM_SUBMITTED':
        return Icons.verified_user_outlined;
      case 'CLAIM_APPROVED':
        return Icons.check_circle_outline;
      case 'CLAIM_REJECTED':
        return Icons.cancel_outlined;
      case 'MESSAGE_RECEIVED':
        return Icons.chat_bubble_outline;
      default:
        return Icons.notifications_outlined;
    }
  }
}
