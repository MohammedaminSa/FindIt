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
      appBar: AppBar(
        title: const Text('Item Details'),
        bottom: const PreferredSize(
          preferredSize: Size.fromHeight(1),
          child: Divider(height: 1),
        ),
      ),
      body: itemAsync.when(
        data: (item) {
          final isOwner = currentUserId == item.userId;
          final typeColor =
              item.isLost ? AppTheme.lostColor : AppTheme.foundColor;

          return SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 36),
            child: ResponsiveCenter(
              maxWidth: 820,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  ClipRRect(
                    borderRadius: BorderRadius.circular(20),
                    child: item.imageUrls.isNotEmpty
                        ? SizedBox(
                            height: 290,
                            child: Stack(
                              children: [
                                PageView.builder(
                                  itemCount: item.imageUrls.length,
                                  onPageChanged: (i) =>
                                      setState(() => _activeImageIndex = i),
                                  itemBuilder: (context, index) {
                                    return Image.network(
                                      AppConfig.resolveMediaUrl(
                                        item.imageUrls[index],
                                      ),
                                      fit: BoxFit.cover,
                                      errorBuilder: (_, _, _) => Container(
                                        color: const Color(0xFFE2E8F0),
                                        child: const Icon(
                                          Icons.broken_image_outlined,
                                          size: 48,
                                          color: AppTheme.mutedColor,
                                        ),
                                      ),
                                    );
                                  },
                                ),
                                if (item.imageUrls.length > 1) ...[
                                  Positioned(
                                    bottom: 14,
                                    right: 14,
                                    child: Container(
                                      padding: const EdgeInsets.symmetric(
                                        horizontal: 10,
                                        vertical: 5,
                                      ),
                                      decoration: BoxDecoration(
                                        color: Colors.black
                                            .withValues(alpha: 0.65),
                                        borderRadius:
                                            BorderRadius.circular(999),
                                      ),
                                      child: Text(
                                        '${_activeImageIndex + 1} / ${item.imageUrls.length}',
                                        style: const TextStyle(
                                          color: Colors.white,
                                          fontSize: 12,
                                          fontWeight: FontWeight.w600,
                                        ),
                                      ),
                                    ),
                                  ),
                                  Positioned(
                                    bottom: 16,
                                    left: 0,
                                    right: 0,
                                    child: Row(
                                      mainAxisAlignment:
                                          MainAxisAlignment.center,
                                      children: List.generate(
                                        item.imageUrls.length,
                                        (i) => Container(
                                          width: i == _activeImageIndex ? 18 : 7,
                                          height: 7,
                                          margin: const EdgeInsets.symmetric(
                                            horizontal: 3,
                                          ),
                                          decoration: BoxDecoration(
                                            color: i == _activeImageIndex
                                                ? Colors.white
                                                : Colors.white54,
                                            borderRadius:
                                                BorderRadius.circular(999),
                                          ),
                                        ),
                                      ),
                                    ),
                                  ),
                                ],
                              ],
                            ),
                          )
                        : Container(
                            height: 170,
                            decoration: BoxDecoration(
                              gradient: LinearGradient(
                                colors: [
                                  typeColor.withValues(alpha: 0.08),
                                  const Color(0xFFF1F5F9),
                                ],
                                begin: Alignment.topLeft,
                                end: Alignment.bottomRight,
                              ),
                              border: Border.all(color: AppTheme.borderColor),
                              borderRadius: BorderRadius.circular(20),
                            ),
                            child: Center(
                              child: Icon(
                                item.category?.materialIcon ??
                                    Icons.inventory_2_outlined,
                                size: 60,
                                color: typeColor.withValues(alpha: 0.65),
                              ),
                            ),
                          ),
                  ),
                  const SizedBox(height: 18),
                  Card(
                    child: Padding(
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
                                ?.copyWith(
                                  fontWeight: FontWeight.w800,
                                  color: AppTheme.inkColor,
                                  letterSpacing: -0.4,
                                ),
                          ),
                          const SizedBox(height: 18),
                          _MetaRow(
                            icon: Icons.place_outlined,
                            iconColor: AppTheme.primaryColor,
                            label: 'Location',
                            value: item.locationName,
                          ),
                          const SizedBox(height: 12),
                          _MetaRow(
                            icon: Icons.calendar_today_outlined,
                            iconColor: AppTheme.secondaryColor,
                            label: item.isLost ? 'Date Lost' : 'Date Found',
                            value: DateFormat.yMMMd()
                                .add_jm()
                                .format(item.dateLostOrFound.toLocal()),
                          ),
                          if (item.reporterName != null &&
                              item.reporterName!.isNotEmpty) ...[
                            const SizedBox(height: 12),
                            _MetaRow(
                              icon: Icons.person_outline,
                              iconColor: AppTheme.mutedColor,
                              label: 'Posted by',
                              value: item.reporterName!,
                            ),
                          ],
                          const Padding(
                            padding: EdgeInsets.symmetric(vertical: 20),
                            child: Divider(),
                          ),
                          const Text(
                            'Description',
                            style: TextStyle(
                              fontSize: 15,
                              fontWeight: FontWeight.w700,
                              color: AppTheme.inkColor,
                            ),
                          ),
                          const SizedBox(height: 8),
                          Text(
                            item.description,
                            style: const TextStyle(
                              fontSize: 15,
                              height: 1.55,
                              color: AppTheme.bodyColor,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 18),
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
          );
        },
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (err, _) => AppEmptyState(
          icon: Icons.error_outline_rounded,
          title: 'Could not load item',
          subtitle: err.toString(),
        ),
      ),
    );
  }
}

class _MetaRow extends StatelessWidget {
  const _MetaRow({
    required this.icon,
    required this.iconColor,
    required this.label,
    required this.value,
  });

  final IconData icon;
  final Color iconColor;
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Container(
          width: 36,
          height: 36,
          decoration: BoxDecoration(
            color: iconColor.withValues(alpha: 0.1),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Icon(icon, size: 18, color: iconColor),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                label,
                style: const TextStyle(
                  fontSize: 11,
                  fontWeight: FontWeight.w600,
                  color: AppTheme.mutedColor,
                ),
              ),
              Text(
                value,
                style: const TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: AppTheme.inkColor,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
