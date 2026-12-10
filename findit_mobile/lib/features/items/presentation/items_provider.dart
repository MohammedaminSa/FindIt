import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../../core/providers/core_providers.dart';
import '../data/item_repository.dart';
import '../domain/item_models.dart';

final itemRepositoryProvider = Provider<ItemRepository>((ref) {
  return ItemRepository(ref.watch(apiClientProvider));
});

final categoriesProvider = FutureProvider<List<CategoryModel>>((ref) async {
  return ref.watch(itemRepositoryProvider).getCategories();
});

class ItemsFeedState {
  const ItemsFeedState({
    this.items = const [],
    this.isLoading = false,
    this.isLoadingMore = false,
    this.errorMessage,
    this.query = '',
    this.selectedType = '', // '', 'LOST', 'FOUND'
    this.selectedCategoryId,
    this.city = '',
    this.page = 1,
    this.totalPages = 1,
  });

  final List<ItemModel> items;
  final bool isLoading;
  final bool isLoadingMore;
  final String? errorMessage;
  final String query;
  final String selectedType;
  final int? selectedCategoryId;
  final String city;
  final int page;
  final int totalPages;

  bool get hasMore => page < totalPages;

  ItemsFeedState copyWith({
    List<ItemModel>? items,
    bool? isLoading,
    bool? isLoadingMore,
    String? errorMessage,
    bool clearError = false,
    String? query,
    String? selectedType,
    int? selectedCategoryId,
    bool clearCategory = false,
    String? city,
    int? page,
    int? totalPages,
  }) {
    return ItemsFeedState(
      items: items ?? this.items,
      isLoading: isLoading ?? this.isLoading,
      isLoadingMore: isLoadingMore ?? this.isLoadingMore,
      errorMessage: clearError ? null : (errorMessage ?? this.errorMessage),
      query: query ?? this.query,
      selectedType: selectedType ?? this.selectedType,
      selectedCategoryId:
          clearCategory ? null : (selectedCategoryId ?? this.selectedCategoryId),
      city: city ?? this.city,
      page: page ?? this.page,
      totalPages: totalPages ?? this.totalPages,
    );
  }
}

class ItemsFeedNotifier extends StateNotifier<ItemsFeedState> {
  ItemsFeedNotifier(this._repo) : super(const ItemsFeedState()) {
    refresh();
  }

  final ItemRepository _repo;

  Future<void> refresh() async {
    state = state.copyWith(isLoading: true, clearError: true, page: 1);
    try {
      final res = await _repo.searchItems(
        query: state.query,
        type: state.selectedType,
        categoryId: state.selectedCategoryId,
        city: state.city,
        page: 1,
      );
      state = state.copyWith(
        items: res.items,
        isLoading: false,
        page: res.page,
        totalPages: res.totalPages == 0 ? 1 : res.totalPages,
      );
    } on ApiException catch (e) {
      state = state.copyWith(isLoading: false, errorMessage: e.message);
    } catch (_) {
      state = state.copyWith(
        isLoading: false,
        errorMessage: 'Failed to load items. Pull to refresh.',
      );
    }
  }

  Future<void> loadMore() async {
    if (state.isLoading || state.isLoadingMore || !state.hasMore) return;
    final nextPage = state.page + 1;
    state = state.copyWith(isLoadingMore: true);
    try {
      final res = await _repo.searchItems(
        query: state.query,
        type: state.selectedType,
        categoryId: state.selectedCategoryId,
        city: state.city,
        page: nextPage,
      );
      state = state.copyWith(
        items: [...state.items, ...res.items],
        isLoadingMore: false,
        page: res.page,
        totalPages: res.totalPages == 0 ? 1 : res.totalPages,
      );
    } catch (_) {
      state = state.copyWith(isLoadingMore: false);
    }
  }

  void setQuery(String query) {
    state = state.copyWith(query: query);
    refresh();
  }

  void setType(String type) {
    if (state.selectedType == type) return;
    state = state.copyWith(selectedType: type);
    refresh();
  }

  void setCategory(int? categoryId) {
    if (state.selectedCategoryId == categoryId) {
      state = state.copyWith(clearCategory: true);
    } else {
      state = state.copyWith(selectedCategoryId: categoryId);
    }
    refresh();
  }

  void setCity(String city) {
    state = state.copyWith(city: city);
    refresh();
  }
}

final itemsFeedProvider =
    StateNotifierProvider<ItemsFeedNotifier, ItemsFeedState>((ref) {
  return ItemsFeedNotifier(ref.watch(itemRepositoryProvider));
});

final itemDetailProvider =
    FutureProvider.family<ItemModel, String>((ref, itemId) async {
  return ref.watch(itemRepositoryProvider).getItemById(itemId);
});

final myItemsProvider = FutureProvider<List<ItemModel>>((ref) async {
  final res = await ref.watch(itemRepositoryProvider).getMyItems();
  return res.items;
});
