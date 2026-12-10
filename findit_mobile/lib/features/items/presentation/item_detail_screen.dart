import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../../core/config/app_config.dart';
import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import '../../auth/presentation/auth_provider.dart';
import '../../claims/presentation/claim_modal.dart';
import 'items_provider.dart';

class ItemDetailScreen extends ConsumerStatefulWidget {
  const ItemDetailScreen({super.key, required this.itemId});

  final String itemId;

  @override
  ConsumerState<ItemDetailScreen> createState() => _ItemDetailScreenState();
}

class _ItemDetailScreenState extends ConsumerState<ItemDetailScreen> {
  int _activeImageIndex = 0;
  bool _updating = false;

  Future<void> _markResolved() async {
    setState(() => _updating = true);
    try {
      await ref
          .read(itemRepositoryProvider)
          .updateItemStatus(widget.itemId, 'RESOLVED');
      ref.invalidate(itemDetailProvider(widget.itemId));
      ref.invalidate(itemsFeedProvider);
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Item marked as RESOLVED')),
        );
      }
    } on ApiException catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(e.message)));
      }
    } finally {
      if (mounted) setState(() => _updating = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final itemAsync = ref.watch(itemDetailProvider(widget.itemId));
    final currentUserId = ref.watch(authProvider).user?.id ?? '';

    return Scaffold(
      appBar: AppBar(title: const Text('Item Details')),
      body: itemAsync.when(
        data: (item) {
          final isOwner = currentUserId == item.userId;
          final typeColor =
              item.isLost ? AppTheme.lostColor : AppTheme.foundColor;

          return ListView(
            padding: const EdgeInsets.only(bottom: 32),
            children: [
              if (item.imageUrls.isNotEmpty) ...[
                SizedBox(
                  height: 260,
                  child: Stack(
                    children: [
                      PageView.builder(
                        itemCount: item.imageUrls.length,
                        onPageChanged: (i) =>
                            setState(() => _activeImageIndex = i),
                        itemBuilder: (context, index) {
                          return Image.network(
                            AppConfig.resolveMediaUrl(item.imageUrls[index]),
                            fit: BoxFit.cover,
                            errorBuilder: (_, _, _) => Container(
                              color: const Color(0xFFE2E8F0),
                              child: const Icon(
                                Icons.broken_image_outlined,
                                size: 48,
                              ),
                            ),
                          );
                        },
                      ),
                      if (item.imageUrls.length > 1)
                        Positioned(
                          bottom: 12,
                          right: 12,
                          child: Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 10,
                              vertical: 4,
                            ),
                            decoration: BoxDecoration(
                              color: Colors.black54,
                              borderRadius: BorderRadius.circular(999),
                            ),
                            child: Text(
                              '${_activeImageIndex + 1} / ${item.imageUrls.length}',
                              style: const TextStyle(
                                color: Colors.white,
                                fontSize: 12,
                              ),
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              ] else
                Container(
                  height: 160,
                  color: const Color(0xFFF1F5F9),
                  child: Icon(
                    item.category?.materialIcon ?? Icons.inventory_2_outlined,
                    size: 56,
                    color: const Color(0xFF94A3B8),
                  ),
                ),
              Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: [
                        StatusPill(label: item.type, color: typeColor),
                        StatusPill(
                          label: item.status,
                          color: item.isActive
                              ? AppTheme.secondaryColor
                              : AppTheme.claimedColor,
                        ),
                        if (item.category != null)
                          StatusPill(
                            label: item.category!.name,
                            color: AppTheme.primaryColor,
                            icon: item.category!.materialIcon,
                          ),
                      ],
                    ),
                    const SizedBox(height: 14),
                    Text(
                      item.title,
                      style: Theme.of(context)
                          .textTheme
                          .headlineSmall
                          ?.copyWith(fontWeight: FontWeight.w800),
                    ),
                    const SizedBox(height: 12),
                    Row(
                      children: [
                        const Icon(
                          Icons.location_on_outlined,
                          size: 18,
                          color: AppTheme.primaryColor,
                        ),
                        const SizedBox(width: 6),
                        Expanded(
                          child: Text(
                            item.locationName,
                            style: const TextStyle(
                              fontWeight: FontWeight.w600,
                              fontSize: 15,
                            ),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    Row(
                      children: [
                        const Icon(
                          Icons.calendar_today_outlined,
                          size: 16,
                          color: Color(0xFF64748B),
                        ),
                        const SizedBox(width: 8),
                        Text(
                          DateFormat.yMMMd()
                              .add_jm()
                              .format(item.dateLostOrFound.toLocal()),
                          style: const TextStyle(color: Color(0xFF64748B)),
                        ),
                      ],
                    ),
                    if (item.reporterName != null &&
                        item.reporterName!.isNotEmpty) ...[
                      const SizedBox(height: 6),
                      Row(
                        children: [
                          const Icon(
                            Icons.person_outline,
                            size: 16,
                            color: Color(0xFF64748B),
                          ),
                          const SizedBox(width: 8),
                          Text(
                            'Posted by ${item.reporterName}',
                            style: const TextStyle(color: Color(0xFF64748B)),
                          ),
                        ],
                      ),
                    ],
                    const Divider(height: 28),
                    const Text(
                      'Description',
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      item.description,
                      style: const TextStyle(fontSize: 15, height: 1.5),
                    ),
                    const SizedBox(height: 28),
                    if (isOwner) ...[
                      ElevatedButton.icon(
                        onPressed: () =>
                            context.push('/items/${item.id}/claims'),
                        icon: const Icon(Icons.fact_check_outlined),
                        label: const Text('Review Claims'),
                      ),
                      if (item.status != 'RESOLVED') ...[
                        const SizedBox(height: 12),
                        OutlinedButton.icon(
                          onPressed: _updating ? null : _markResolved,
                          icon: const Icon(Icons.check_circle_outline),
                          label: const Text('Mark as Resolved'),
                        ),
                      ],
                    ] else ...[
                      if (item.isActive)
                        ElevatedButton.icon(
                          onPressed: () async {
                            final submitted = await showClaimItemModal(
                              context,
                              itemId: item.id,
                              itemTitle: item.title,
                            );
                            if (submitted && context.mounted) {
                              ScaffoldMessenger.of(context).showSnackBar(
                                const SnackBar(
                                  content: Text(
                                    'Ownership claim submitted for review!',
                                  ),
                                ),
                              );
                            }
                          },
                          icon: const Icon(Icons.verified_user_outlined),
                          label: const Text('Claim This Item'),
                        ),
                      const SizedBox(height: 12),
                      OutlinedButton.icon(
                        onPressed: () => context.push('/items/${item.id}/chat'),
                        icon: const Icon(Icons.chat_bubble_outline),
                        label: const Text('Message Poster'),
                      ),
                    ],
                  ],
                ),
              ),
            ],
          );
        },
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (err, _) => Center(child: Text(err.toString())),
      ),
    );
  }
}
