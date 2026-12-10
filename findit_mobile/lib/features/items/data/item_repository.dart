import '../../../core/network/api_client.dart';
import '../domain/item_models.dart';

class ItemRepository {
  ItemRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<List<CategoryModel>> getCategories() async {
    final data = await _apiClient.get('/categories') as List<dynamic>;
    return data
        .whereType<Map<String, dynamic>>()
        .map(CategoryModel.fromJson)
        .toList();
  }

  Future<PaginatedItemsResponse> searchItems({
    String query = '',
    String type = '',
    int? categoryId,
    String city = '',
    String status = '',
    int page = 1,
    int limit = 20,
  }) async {
    final params = <String, String>{
      'page': page.toString(),
      'limit': limit.toString(),
    };
    if (query.trim().isNotEmpty) params['q'] = query.trim();
    if (type.isNotEmpty) params['type'] = type;
    if (categoryId != null && categoryId > 0) {
      params['category_id'] = categoryId.toString();
    }
    if (city.trim().isNotEmpty) params['city'] = city.trim();
    if (status.isNotEmpty) params['status'] = status;

    final json = await _apiClient.get('/items', queryParams: params)
        as Map<String, dynamic>;
    return PaginatedItemsResponse.fromJson(json);
  }

  Future<PaginatedItemsResponse> getMyItems({int page = 1, int limit = 20}) async {
    final json = await _apiClient.get(
      '/items/me',
      queryParams: {'page': page.toString(), 'limit': limit.toString()},
    ) as Map<String, dynamic>;
    return PaginatedItemsResponse.fromJson(json);
  }

  Future<ItemModel> getItemById(String id) async {
    final json = await _apiClient.get('/items/$id') as Map<String, dynamic>;
    return ItemModel.fromJson(json);
  }

  Future<List<String>> uploadImages(List<String> filePaths) async {
    if (filePaths.isEmpty) return const [];
    return _apiClient.uploadImages(filePaths);
  }

  Future<ItemModel> createItem({
    required String type,
    required String title,
    required String description,
    required int categoryId,
    required String locationName,
    double? latitude,
    double? longitude,
    required DateTime dateLostOrFound,
    List<String> imageUrls = const [],
  }) async {
    final payload = <String, dynamic>{
      'type': type,
      'title': title.trim(),
      'description': description.trim(),
      'category_id': categoryId,
      'location_name': locationName.trim(),
      'date_lost_or_found': dateLostOrFound.toUtc().toIso8601String(),
      'image_urls': imageUrls,
    };
    if (latitude != null) payload['latitude'] = latitude;
    if (longitude != null) payload['longitude'] = longitude;

    final json =
        await _apiClient.post('/items', body: payload) as Map<String, dynamic>;
    return ItemModel.fromJson(json);
  }

  Future<ItemModel> updateItemStatus(String id, String status) async {
    final json = await _apiClient.patch(
      '/items/$id/status',
      body: {'status': status},
    ) as Map<String, dynamic>;
    return ItemModel.fromJson(json);
  }

  Future<void> deleteItem(String id) async {
    await _apiClient.delete('/items/$id');
  }
}
