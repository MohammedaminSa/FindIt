import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/theme/app_theme.dart';
import '../../claims/presentation/claims_provider.dart';
import '../../items/presentation/items_provider.dart';
import 'auth_provider.dart';

class ProfileScreen extends ConsumerWidget {
  const ProfileScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final authState = ref.watch(authProvider);
    final user = authState.user;
    final myItemsAsync = ref.watch(myItemsProvider);
    final myClaimsAsync = ref.watch(myClaimsProvider);

    final itemsCount = myItemsAsync.valueOrNull?.length ?? 0;
    final claimsCount = myClaimsAsync.valueOrNull?.length ?? 0;

    return Scaffold(
      appBar: AppBar(
        title: const Text('Profile'),
        bottom: const PreferredSize(
          preferredSize: Size.fromHeight(1),
          child: Divider(height: 1),
        ),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 8),
            child: TextButton.icon(
              icon: const Icon(Icons.logout_rounded, size: 18),
              label: const Text('Sign Out'),
              style: TextButton.styleFrom(
                foregroundColor: AppTheme.lostColor,
              ),
              onPressed: () async {
                await ref.read(authProvider.notifier).logout();
                if (context.mounted) {
                  context.go('/login');
                }
              },
            ),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async {
          ref.invalidate(myItemsProvider);
          ref.invalidate(myClaimsProvider);
        },
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(16),
          child: ResponsiveCenter(
            maxWidth: 760,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (user != null)
                  Container(
                    padding: const EdgeInsets.all(20),
                    decoration: BoxDecoration(
                      gradient: const LinearGradient(
                        colors: [AppTheme.primaryColor, AppTheme.accentColor],
                        begin: Alignment.topLeft,
                        end: Alignment.bottomRight,
                      ),
                      borderRadius: BorderRadius.circular(20),
                      boxShadow: [
                        BoxShadow(
                          color: AppTheme.accentColor.withValues(alpha: 0.2),
                          blurRadius: 20,
                          offset: const Offset(0, 8),
                        ),
                      ],
                    ),
                    child: Column(
                      children: [
                        Row(
                          children: [
                            CircleAvatar(
                              radius: 30,
                              backgroundColor: Colors.white,
                              child: Text(
                                user.name.isNotEmpty
                                    ? user.name[0].toUpperCase()
                                    : 'U',
                                style: const TextStyle(
                                  fontSize: 24,
                                  fontWeight: FontWeight.w800,
                                  color: AppTheme.primaryColor,
                                ),
                              ),
                            ),
                            const SizedBox(width: 16),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    user.name,
                                    style: const TextStyle(
                                      fontSize: 20,
                                      fontWeight: FontWeight.w800,
                                      color: Colors.white,
                                      letterSpacing: -0.3,
                                    ),
                                  ),
                                  const SizedBox(height: 3),
                                  Text(
                                    user.email,
                                    style: const TextStyle(
                                      color: Colors.white70,
                                      fontSize: 13,
                                    ),
                                  ),
                                  if (user.phone != null &&
                                      user.phone!.isNotEmpty) ...[
                                    const SizedBox(height: 3),
                                    Text(
                                      user.phone!,
                                      style: const TextStyle(
                                        color: Colors.white70,
                                        fontSize: 12,
                                      ),
                                    ),
                                  ],
                                ],
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 18),
                        Row(
                          children: [
                            Expanded(
                              child: _StatPill(
                                label: 'Posted Items',
                                value: '$itemsCount',
                              ),
                            ),
                            const SizedBox(width: 12),
                            Expanded(
                              child: _StatPill(
                                label: 'Submitted Claims',
                                value: '$claimsCount',
                              ),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                const SizedBox(height: 24),
                SectionHeader(title: 'My Posted Items', count: itemsCount),
                const SizedBox(height: 10),
                myItemsAsync.when(
                  data: (items) {
                    if (items.isEmpty) {
                      return const Card(
                        child: Padding(
                          padding: EdgeInsets.all(20),
                          child: Row(
                            children: [
                              Icon(
                                Icons.inventory_2_outlined,
                                color: AppTheme.subtleColor,
                              ),
                              SizedBox(width: 12),
                              Expanded(
                                child: Text(
                                  'You have not posted any items yet.',
                                  style: TextStyle(color: AppTheme.mutedColor),
                                ),
                              ),
                            ],
                          ),
                        ),
                      );
                    }
                    return Column(
                      children: items.map((item) {
                        final typeColor = item.isLost
                            ? AppTheme.lostColor
                            : AppTheme.foundColor;
                        return Card(
                          margin: const EdgeInsets.only(bottom: 10),
                          child: ListTile(
                            contentPadding: const EdgeInsets.symmetric(
                              horizontal: 16,
                              vertical: 6,
                            ),
                            leading: Container(
                              width: 42,
                              height: 42,
                              decoration: BoxDecoration(
                                color: typeColor.withValues(alpha: 0.1),
                                borderRadius: BorderRadius.circular(12),
                              ),
                              child: Icon(
                                item.category?.materialIcon ??
                                    Icons.inventory_2_outlined,
                                color: typeColor,
                                size: 20,
                              ),
                            ),
                            title: Text(
                              item.title,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: const TextStyle(
                                fontWeight: FontWeight.w700,
                                color: AppTheme.inkColor,
                              ),
                            ),
                            subtitle: Text(
                              item.locationName,
                              style:
                                  const TextStyle(color: AppTheme.mutedColor),
                            ),
                            trailing: StatusPill(
                              label: item.status,
                              color: item.isActive
                                  ? AppTheme.foundColor
                                  : AppTheme.claimedColor,
                            ),
                            onTap: () => context.push('/items/${item.id}'),
                          ),
                        );
                      }).toList(),
                    );
                  },
                  loading: () => const Center(
                    child: Padding(
                      padding: EdgeInsets.all(20),
                      child: CircularProgressIndicator(),
                    ),
                  ),
                  error: (_, _) => const AppErrorBanner(
                    message: 'Could not load your items.',
                  ),
                ),
                const SizedBox(height: 24),
                SectionHeader(
                  title: 'My Submitted Claims',
                  count: claimsCount,
                ),
                const SizedBox(height: 10),
                myClaimsAsync.when(
                  data: (claims) {
                    if (claims.isEmpty) {
                      return const Card(
                        child: Padding(
                          padding: EdgeInsets.all(20),
                          child: Row(
                            children: [
                              Icon(
                                Icons.verified_user_outlined,
                                color: AppTheme.subtleColor,
                              ),
                              SizedBox(width: 12),
                              Expanded(
                                child: Text(
                                  'You have not submitted any claims yet.',
                                  style: TextStyle(color: AppTheme.mutedColor),
                                ),
                              ),
                            ],
                          ),
                        ),
                      );
                    }
                    return Column(
                      children: claims.map((claim) {
                        final color = claim.isApproved
                            ? AppTheme.foundColor
                            : claim.isPending
                                ? AppTheme.claimedColor
                                : AppTheme.lostColor;
                        return Card(
                          margin: const EdgeInsets.only(bottom: 10),
                          child: ListTile(
                            contentPadding: const EdgeInsets.symmetric(
                              horizontal: 16,
                              vertical: 8,
                            ),
                            title: Text(
                              claim.itemTitle?.isNotEmpty == true
                                  ? claim.itemTitle!
                                  : 'Claim #${claim.id.substring(0, 8)}',
                              style: const TextStyle(
                                fontWeight: FontWeight.w700,
                                color: AppTheme.inkColor,
                              ),
                            ),
                            subtitle: Padding(
                              padding: const EdgeInsets.only(top: 4),
                              child: Text(
                                claim.proofDescription,
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                                style: const TextStyle(
                                  color: AppTheme.mutedColor,
                                ),
                              ),
                            ),
                            trailing: StatusPill(
                              label: claim.status,
                              color: color,
                            ),
                            onTap: () =>
                                context.push('/items/${claim.itemId}'),
                          ),
                        );
                      }).toList(),
                    );
                  },
                  loading: () => const Center(
                    child: Padding(
                      padding: EdgeInsets.all(20),
                      child: CircularProgressIndicator(),
                    ),
                  ),
                  error: (_, _) => const AppErrorBanner(
                    message: 'Could not load your claims.',
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _StatPill extends StatelessWidget {
  const _StatPill({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          Text(
            label,
            style: const TextStyle(
              color: Colors.white70,
              fontSize: 12,
              fontWeight: FontWeight.w500,
            ),
          ),
          Text(
            value,
            style: const TextStyle(
              color: Colors.white,
              fontSize: 16,
              fontWeight: FontWeight.w800,
            ),
          ),
        ],
      ),
    );
  }
}
