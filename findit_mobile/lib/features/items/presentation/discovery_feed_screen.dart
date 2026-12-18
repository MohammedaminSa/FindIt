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
    setState(() {});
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
            BrandMark(size: 32, iconSize: 18),
            SizedBox(width: 10),
            Text(
              'FindIt',
              style: TextStyle(
                fontWeight: FontWeight.w800,
                fontSize: 20,
                letterSpacing: -0.4,
              ),
            ),
          ],
        ),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 8),
            child: Stack(
              alignment: Alignment.center,
              children: [
                IconButton(
                  tooltip: 'Notifications',
                  icon: const Icon(Icons.notifications_outlined),
                  style: IconButton.styleFrom(
                    backgroundColor: AppTheme.surfaceTint,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                  ),
                  onPressed: () => context.push('/notifications'),
                ),
                if (unreadCount > 0)
                  Positioned(
                    top: 6,
                    right: 6,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 5,
                        vertical: 1,
                      ),
                      decoration: BoxDecoration(
                        color: AppTheme.lostColor,
                        borderRadius: BorderRadius.circular(999),
                        border: Border.all(color: Colors.white, width: 1.5),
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
          ),
        ],
      ),
      body: Column(
        children: [
          Container(
            width: double.infinity,
            decoration: const BoxDecoration(
              color: Colors.white,
              border: Border(bottom: BorderSide(color: AppTheme.borderColor)),
            ),
            child: ResponsiveCenter(
              maxWidth: 980,
              padding: const EdgeInsets.fromLTRB(16, 10, 16, 14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  LayoutBuilder(
                    builder: (context, constraints) {
                      final searchField = TextField(
                        controller: _searchCtrl,
                        onChanged: _onSearchChanged,
                        decoration: InputDecoration(
                          hintText: 'Search lost or found items...',
                          prefixIcon: const Icon(
                            Icons.search_rounded,
                            color: AppTheme.mutedColor,
                          ),
                          isDense: true,
                          filled: true,
                          fillColor: const Color(0xFFF1F5F9),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(14),
                            borderSide: BorderSide.none,
                          ),
                          enabledBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(14),
                            borderSide: BorderSide.none,
                          ),
                          focusedBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(14),
                            borderSide: const BorderSide(
                              color: AppTheme.accentColor,
                              width: 1.6,
                            ),
                          ),
                          suffixIcon: _searchCtrl.text.isNotEmpty
                              ? IconButton(
                                  icon: const Icon(Icons.clear_rounded),
                                  onPressed: () {
                                    _searchCtrl.clear();
                                    setState(() {});
                                    ref
                                        .read(itemsFeedProvider.notifier)
                                        .setQuery('');
                                  },
                                )
                              : null,
                        ),
                      );
                      final segmented = SegmentedButton<String>(
                        showSelectedIcon: false,
                        segments: const [
                          ButtonSegment(value: '', label: Text('All')),
                          ButtonSegment(value: 'LOST', label: Text('Lost')),
                          ButtonSegment(value: 'FOUND', label: Text('Found')),
                        ],
                        selected: {feedState.selectedType},
                        onSelectionChanged: (selection) {
                          ref
                              .read(itemsFeedProvider.notifier)
                              .setType(selection.first);
                        },
                      );

                      if (constraints.maxWidth >= 600) {
                        return Row(
                          children: [
                            Expanded(child: searchField),
                            const SizedBox(width: 12),
                            SizedBox(width: 220, child: segmented),
                          ],
                        );
                      }
                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          searchField,
                          const SizedBox(height: 10),
                          segmented,
                        ],
                      );
                    },
                  ),
                  const SizedBox(height: 12),
                  categoriesAsync.when(
                    data: (categories) => SizedBox(
                      height: 36,
                      child: ListView.separated(
                        scrollDirection: Axis.horizontal,
                        itemCount: categories.length + 1,
                        separatorBuilder: (_, _) => const SizedBox(width: 8),
                        itemBuilder: (context, index) {
                          if (index == 0) {
                            final selected =
                                feedState.selectedCategoryId == null;
                            return FilterChip(
                              label: const Text('All Categories'),
                              selected: selected,
                              onSelected: (_) => ref
                                  .read(itemsFeedProvider.notifier)
                                  .setCategory(null),
                            );
                          }
                          final cat = categories[index - 1];
                          final selected =
                              feedState.selectedCategoryId == cat.id;
                          return FilterChip(
                            avatar: Icon(
                              cat.materialIcon,
                              size: 16,
                              color: selected
                                  ? AppTheme.primaryColor
                                  : AppTheme.mutedColor,
                            ),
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
          const SizedBox(height: 60),
          AppEmptyState(
            icon: Icons.cloud_off_rounded,
            title: 'Connection unavailable',
            subtitle: feedState.errorMessage!,
            actionLabel: 'Retry',
            onAction: () => ref.read(itemsFeedProvider.notifier).refresh(),
          ),
        ],
      );
    }

    if (feedState.items.isEmpty) {
      return ListView(
        children: const [
          SizedBox(height: 70),
          AppEmptyState(
            icon: Icons.inventory_2_outlined,
            title: 'No matching items found',
            subtitle: 'Try adjusting your search keywords or filters.',
          ),
        ],
      );
    }

    return LayoutBuilder(
      builder: (context, constraints) {
        final isGrid = constraints.maxWidth >= 720;
        final horizontalPadding =
            constraints.maxWidth > 980 ? (constraints.maxWidth - 948) / 2 : 16.0;

        if (!isGrid) {
          return ListView.separated(
            controller: _scrollCtrl,
            padding: EdgeInsets.symmetric(
              horizontal: horizontalPadding,
              vertical: 16,
            ),
            itemCount:
                feedState.items.length + (feedState.isLoadingMore ? 1 : 0),
            separatorBuilder: (_, _) => const SizedBox(height: 12),
            itemBuilder: (context, index) {
              if (index >= feedState.items.length) {
                return const Center(
                  child: Padding(
                    padding: EdgeInsets.all(14),
                    child: CircularProgressIndicator(),
                  ),
                );
              }
              return _ItemCard(item: feedState.items[index]);
            },
          );
        }

        return GridView.builder(
          controller: _scrollCtrl,
          padding: EdgeInsets.symmetric(
            horizontal: horizontalPadding,
            vertical: 20,
          ),
          gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
            crossAxisCount: 2,
            mainAxisSpacing: 14,
            crossAxisSpacing: 14,
            mainAxisExtent: 148,
          ),
          itemCount: feedState.items.length + (feedState.isLoadingMore ? 1 : 0),
          itemBuilder: (context, index) {
            if (index >= feedState.items.length) {
              return const Center(child: CircularProgressIndicator());
            }
            return _ItemCard(item: feedState.items[index]);
          },
        );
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
          padding: const EdgeInsets.all(14),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              ClipRRect(
                borderRadius: BorderRadius.circular(14),
                child: Container(
                  width: 102,
                  height: 112,
                  decoration: BoxDecoration(
                    color: item.isLost
                        ? const Color(0xFFFFF1F2)
                        : const Color(0xFFECFDF5),
                  ),
                  child: item.imageUrls.isNotEmpty
                      ? Image.network(
                          AppConfig.resolveMediaUrl(item.imageUrls.first),
                          fit: BoxFit.cover,
                          errorBuilder: (_, _, _) => Icon(
                            item.category?.materialIcon ??
                                Icons.image_not_supported_outlined,
                            size: 34,
                            color: AppTheme.subtleColor,
                          ),
                        )
                      : Icon(
                          item.category?.materialIcon ??
                              Icons.inventory_2_outlined,
                          size: 34,
                          color: typeColor.withValues(alpha: 0.7),
                        ),
                ),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 6,
                      runSpacing: 4,
                      children: [
                        StatusPill(label: item.type, color: typeColor),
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
                        color: AppTheme.inkColor,
                        letterSpacing: -0.2,
                      ),
                    ),
                    const SizedBox(height: 6),
                    Row(
                      children: [
                        const Icon(
                          Icons.place_outlined,
                          size: 15,
                          color: AppTheme.mutedColor,
                        ),
                        const SizedBox(width: 4),
                        Expanded(
                          child: Text(
                            item.locationName,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 13,
                              color: AppTheme.mutedColor,
                              fontWeight: FontWeight.w500,
                            ),
                          ),
                        ),
                      ],
                    ),
                    const Spacer(),
                    Row(
                      children: [
                        const Icon(
                          Icons.schedule_rounded,
                          size: 13,
                          color: AppTheme.subtleColor,
                        ),
                        const SizedBox(width: 4),
                        Text(
                          DateFormat.yMMMd()
                              .format(item.dateLostOrFound.toLocal()),
                          style: const TextStyle(
                            fontSize: 12,
                            color: AppTheme.subtleColor,
                            fontWeight: FontWeight.w500,
                          ),
                        ),
                        if (item.category != null) ...[
                          const Spacer(),
                          Text(
                            item.category!.name,
                            style: const TextStyle(
                              fontSize: 11,
                              color: AppTheme.primaryColor,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ],
                      ],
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
