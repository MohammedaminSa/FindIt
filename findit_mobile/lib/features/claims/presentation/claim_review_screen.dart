import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import '../../items/presentation/items_provider.dart';
import 'claims_provider.dart';

class ClaimReviewScreen extends ConsumerStatefulWidget {
  const ClaimReviewScreen({super.key, required this.itemId});

  final String itemId;

  @override
  ConsumerState<ClaimReviewScreen> createState() => _ClaimReviewScreenState();
}

class _ClaimReviewScreenState extends ConsumerState<ClaimReviewScreen> {
  String? _busyClaimId;

  Future<void> _updateStatus(String claimId, String status) async {
    setState(() => _busyClaimId = claimId);
    try {
      await ref.read(claimRepositoryProvider).updateClaimStatus(
            claimId: claimId,
            status: status,
          );
      ref.invalidate(itemClaimsProvider(widget.itemId));
      ref.invalidate(itemDetailProvider(widget.itemId));
      ref.invalidate(itemsFeedProvider);
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Claim marked as $status')),
        );
      }
    } on ApiException catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
    } finally {
      if (mounted) {
        setState(() => _busyClaimId = null);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final claimsAsync = ref.watch(itemClaimsProvider(widget.itemId));

    return Scaffold(
      appBar: AppBar(
        title: const Text('Review Claims'),
        bottom: const PreferredSize(
          preferredSize: Size.fromHeight(1),
          child: Divider(height: 1),
        ),
      ),
      body: claimsAsync.when(
        data: (claims) {
          if (claims.isEmpty) {
            return const AppEmptyState(
              icon: Icons.fact_check_outlined,
              title: 'No claims yet',
              subtitle:
                  'Claims submitted by users for this item will appear here for review.',
            );
          }

          return ListView.separated(
            padding: const EdgeInsets.all(16),
            itemCount: claims.length,
            separatorBuilder: (_, _) => const SizedBox(height: 12),
            itemBuilder: (context, index) {
              final claim = claims[index];
              final statusColor = claim.isApproved
                  ? AppTheme.foundColor
                  : claim.isPending
                      ? AppTheme.claimedColor
                      : AppTheme.lostColor;
              final isBusy = _busyClaimId == claim.id;
              final claimantLabel = claim.claimantName?.isNotEmpty == true
                  ? claim.claimantName!
                  : 'Claimant';

              return ResponsiveCenter(
                maxWidth: 760,
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.all(18),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            CircleAvatar(
                              radius: 18,
                              backgroundColor: AppTheme.primarySoft,
                              child: Text(
                                claimantLabel[0].toUpperCase(),
                                style: const TextStyle(
                                  fontWeight: FontWeight.w700,
                                  color: AppTheme.primaryColor,
                                ),
                              ),
                            ),
                            const SizedBox(width: 12),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    claimantLabel,
                                    style: const TextStyle(
                                      fontWeight: FontWeight.w700,
                                      fontSize: 15,
                                      color: AppTheme.inkColor,
                                    ),
                                  ),
                                  Text(
                                    DateFormat.yMMMd()
                                        .add_jm()
                                        .format(claim.createdAt.toLocal()),
                                    style: const TextStyle(
                                      fontSize: 12,
                                      color: AppTheme.mutedColor,
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            StatusPill(
                              label: claim.status,
                              color: statusColor,
                            ),
                          ],
                        ),
                        const SizedBox(height: 14),
                        Container(
                          width: double.infinity,
                          padding: const EdgeInsets.all(12),
                          decoration: BoxDecoration(
                            color: AppTheme.surfaceTint,
                            borderRadius: BorderRadius.circular(12),
                            border: Border.all(color: AppTheme.borderColor),
                          ),
                          child: Text(
                            claim.proofDescription,
                            style: const TextStyle(
                              fontSize: 14,
                              height: 1.45,
                              color: AppTheme.bodyColor,
                            ),
                          ),
                        ),
                        const SizedBox(height: 14),
                        Row(
                          children: [
                            OutlinedButton.icon(
                              onPressed: () => context.push(
                                '/items/${widget.itemId}/chat?partnerId=${claim.claimantId}',
                              ),
                              icon: const Icon(
                                Icons.chat_bubble_outline,
                                size: 16,
                              ),
                              label: const Text('Message'),
                            ),
                            const Spacer(),
                            if (claim.isPending) ...[
                              TextButton(
                                onPressed: isBusy
                                    ? null
                                    : () => _updateStatus(claim.id, 'REJECTED'),
                                style: TextButton.styleFrom(
                                  foregroundColor: AppTheme.lostColor,
                                ),
                                child: const Text('Reject'),
                              ),
                              const SizedBox(width: 8),
                              FilledButton(
                                onPressed: isBusy
                                    ? null
                                    : () => _updateStatus(claim.id, 'APPROVED'),
                                style: FilledButton.styleFrom(
                                  backgroundColor: AppTheme.foundColor,
                                ),
                                child: isBusy
                                    ? const SizedBox(
                                        height: 16,
                                        width: 16,
                                        child: CircularProgressIndicator(
                                          strokeWidth: 2,
                                          color: Colors.white,
                                        ),
                                      )
                                    : const Text('Approve'),
                              ),
                            ],
                          ],
                        ),
                      ],
                    ),
                  ),
                ),
              );
            },
          );
        },
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (err, _) => AppEmptyState(
          icon: Icons.error_outline_rounded,
          title: 'Could not load claims',
          subtitle: err.toString(),
        ),
      ),
    );
  }
}
