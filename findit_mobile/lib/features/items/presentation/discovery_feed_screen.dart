import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../../core/config/app_config.dart';
import '../../../core/theme/app_theme.dart';
import '../../messaging/presentation/messaging_provider.dart';
import '../domain/item_models.dart';
import 'items_provider.dart';

class DiscoveryFeedScreen extends ConsumerStatefulWidget {
  const DiscoveryFeedScreen({super.key});

  @override
  ConsumerState<DiscoveryFeedScreen> createState() =>
      _DiscoveryFeedScreenState();
}

class _DiscoveryFeedScreenState extends ConsumerState<DiscoveryFeedScreen> {
  final _searchCtrl = TextEditingController();
  final _scrollCtrl = ScrollController();
  Timer? _debounce;

  @override
  void initState() {
    super.initState();
    _scrollCtrl.addListener(_onScroll);
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _searchCtrl.dispose();
    _scrollCtrl.dispose();
    super.dispose();
  }

  void _onScroll() {
    if (_scrollCtrl.position.pixels >=
        _scrollCtrl.position.maxScrollExtent - 200) {
      ref.read(itemsFeedProvider.notifier).loadMore();
    }
  }

  void _onSearchChanged(String value) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 400), () {
      ref.read(itemsFeedProvider.notifier).setQuery(value);
    });
  }

  @override
  Widget build(BuildContext context) {
    final feedState = ref.watch(itemsFeedProvider);
    final categoriesAsync = ref.watch(categoriesProvider);
    final notifsAsync = ref.watch(notificationsProvider);
    final unreadCount = notifsAsync.valueOrNull?.unreadCount ?? 0;

    return Scaffold(
      appBar: AppBar(
        title: const Row(
          children: [
            Icon(Icons.travel_explore_rounded, color: AppTheme.primaryColor),
            SizedBox(width: 8),
            Text(
              'FindIt',
              style: TextStyle(fontWeight: FontWeight.w800),
            ),
          ],
        ),
        actions: [
          Stack(
            alignment: Alignment.center,
            children: [
              IconButton(
                tooltip: 'Notifications',
                icon: const Icon(Icons.notifications_outlined),
                onPressed: () => context.push('/notifications'),
              ),
              if (unreadCount > 0)
                Positioned(
                  top: 8,
                  right: 8,
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 5,
                      vertical: 1,
                    ),
                    decoration: BoxDecoration(
                      color: AppTheme.lostColor,
                      borderRadius: BorderRadius.circular(999),
                    ),
                    child: Text(
                      unreadCount > 99 ? '99+' : '$unreadCount',
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 10,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
      body: Column(
        children: [
          Container(
            color: Colors.white,
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
            child: Column(
              children: [
                TextField(
                  controller: _searchCtrl,
                  onChanged: _onSearchChanged,
                  decoration: InputDecoration(
                    hintText: 'Search lost or found items...',
                    prefixIcon: const Icon(Icons.search_rounded),
                    isDense: true,
                    suffixIcon: _searchCtrl.text.isNotEmpty
                        ? IconButton(
                            icon: const Icon(Icons.clear_rounded),
                            onPressed: () {
                              _searchCtrl.clear();
                              ref.read(itemsFeedProvider.notifier).setQuery('');
                            },
                          )
                        : null,
                  ),
                ),
                const SizedBox(height: 10),
                SegmentedButton<String>(
                  segments: const [
                    ButtonSegment(value: '', label: Text('All')),
                    ButtonSegment(value: 'LOST', label: Text('Lost')),
                    ButtonSegment(value: 'FOUND', label: Text('Found')),
                  ],
                  selected: {feedState.selectedType},
                  onSelectionChanged: (selection) {
                    ref.read(itemsFeedProvider.notifier).setType(selection.first);
                  },
                ),
                const SizedBox(height: 10),
                categoriesAsync.when(
                  data: (categories) => SizedBox(
                    height: 36,
                    child: ListView.separated(
                      scrollDirection: Axis.horizontal,
                      itemCount: categories.length + 1,
                      separatorBuilder: (_, _) => const SizedBox(width: 8),
                      itemBuilder: (context, index) {
                        if (index == 0) {
                          final selected = feedState.selectedCategoryId == null;
                          return FilterChip(
                            label: const Text('All Categories'),
                            selected: selected,
                            onSelected: (_) => ref
                                .read(itemsFeedProvider.notifier)
                                .setCategory(null),
                          );
                        }
                        final cat = categories[index - 1];
                        final selected = feedState.selectedCategoryId == cat.id;
                        return FilterChip(
                          avatar: Icon(cat.materialIcon, size: 16),
                          label: Text(cat.name),
                          selected: selected,
                          onSelected: (_) => ref
                              .read(itemsFeedProvider.notifier)
                              .setCategory(cat.id),
                        );
                      },
                    ),
                  ),
                  loading: () => const SizedBox.shrink(),
                  error: (_, _) => const SizedBox.shrink(),
                ),
              ],
            ),
          ),
          Expanded(
            child: RefreshIndicator(
              onRefresh: () => ref.read(itemsFeedProvider.notifier).refresh(),
              child: _buildFeedBody(feedState),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildFeedBody(ItemsFeedState feedState) {
    if (feedState.isLoading && feedState.items.isEmpty) {
      return const Center(child: CircularProgressIndicator());
    }

    if (feedState.errorMessage != null && feedState.items.isEmpty) {
      return ListView(
        children: [
          const SizedBox(height: 100),
          Center(
            child: Column(
              children: [
                const Icon(
                  Icons.cloud_off_rounded,
                  size: 48,
                  color: Color(0xFF94A3B8),
                ),
                const SizedBox(height: 12),
                Text(feedState.errorMessage!),
                const SizedBox(height: 12),
                ElevatedButton(
                  onPressed: () =>
                      ref.read(itemsFeedProvider.notifier).refresh(),
                  child: const Text('Retry'),
                ),
              ],
            ),
          ),
        ],
      );
    }

    if (feedState.items.isEmpty) {
      return ListView(
        children: const [
          SizedBox(height: 110),
          Center(
            child: Column(
              children: [
                Icon(
                  Icons.inventory_2_outlined,
                  size: 52,
                  color: Color(0xFF94A3B8),
                ),
                SizedBox(height: 12),
                Text(
                  'No matching items found',
                  style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
                ),
                SizedBox(height: 4),
                Text(
                  'Try adjusting your search keywords or filters.',
                  style: TextStyle(color: Color(0xFF64748B)),
                ),
              ],
            ),
          ),
        ],
      );
    }

    return ListView.separated(
      controller: _scrollCtrl,
      padding: const EdgeInsets.all(16),
      itemCount: feedState.items.length + (feedState.isLoadingMore ? 1 : 0),
      separatorBuilder: (_, _) => const SizedBox(height: 12),
      itemBuilder: (context, index) {
        if (index >= feedState.items.length) {
          return const Center(
            child: Padding(
              padding: EdgeInsets.all(12),
              child: CircularProgressIndicator(),
            ),
          );
        }
        return _ItemCard(item: feedState.items[index]);
      },
    );
  }
}

class _ItemCard extends StatelessWidget {
  const _ItemCard({required this.item});

  final ItemModel item;

  @override
  Widget build(BuildContext context) {
    final typeColor = item.isLost ? AppTheme.lostColor : AppTheme.foundColor;
    final statusColor = item.isActive
        ? AppTheme.secondaryColor
        : item.status == 'CLAIMED'
            ? AppTheme.claimedColor
            : AppTheme.resolvedColor;

    return Card(
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => context.push('/items/${item.id}'),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              ClipRRect(
                borderRadius: BorderRadius.circular(12),
                child: Container(
                  width: 88,
                  height: 88,
                  color: const Color(0xFFF1F5F9),
                  child: item.imageUrls.isNotEmpty
                      ? Image.network(
                          AppConfig.resolveMediaUrl(item.imageUrls.first),
                          fit: BoxFit.cover,
                          errorBuilder: (_, _, _) => Icon(
                            item.category?.materialIcon ??
                                Icons.image_not_supported_outlined,
                            size: 32,
                            color: const Color(0xFF94A3B8),
                          ),
                        )
                      : Icon(
                          item.category?.materialIcon ??
                              Icons.inventory_2_outlined,
                          size: 32,
                          color: const Color(0xFF64748B),
                        ),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        StatusPill(label: item.type, color: typeColor),
                        const SizedBox(width: 6),
                        StatusPill(label: item.status, color: statusColor),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text(
                      item.title,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Row(
                      children: [
                        const Icon(
                          Icons.location_on_outlined,
                          size: 14,
                          color: Color(0xFF64748B),
                        ),
                        const SizedBox(width: 4),
                        Expanded(
                          child: Text(
                            item.locationName,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 13,
                              color: Color(0xFF64748B),
                            ),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      DateFormat.yMMMd().format(item.dateLostOrFound.toLocal()),
                      style: const TextStyle(
                        fontSize: 12,
                        color: Color(0xFF94A3B8),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
