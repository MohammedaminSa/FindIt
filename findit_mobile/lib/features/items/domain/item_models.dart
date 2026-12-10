import 'package:flutter/material.dart';

class CategoryModel {
  const CategoryModel({
    required this.id,
    required this.name,
    required this.icon,
  });

  final int id;
  final String name;
  final String icon;

  factory CategoryModel.fromJson(Map<String, dynamic> json) {
    return CategoryModel(
      id: (json['id'] as num?)?.toInt() ?? 0,
      name: json['name']?.toString() ?? '',
      icon: json['icon']?.toString() ?? 'category',
    );
  }

  IconData get materialIcon {
    switch (icon) {
      case 'devices':
        return Icons.devices_outlined;
      case 'account_balance_wallet':
        return Icons.account_balance_wallet_outlined;
      case 'vpn_key':
        return Icons.vpn_key_outlined;
      case 'backpack':
        return Icons.backpack_outlined;
      case 'badge':
        return Icons.badge_outlined;
      case 'watch':
        return Icons.watch_outlined;
      case 'checkroom':
        return Icons.checkroom_outlined;
      case 'pets':
        return Icons.pets_outlined;
      default:
        return Icons.category_outlined;
    }
  }
}

class ItemModel {
  const ItemModel({
    required this.id,
    required this.userId,
    required this.type,
    required this.title,
    required this.description,
    required this.categoryId,
    required this.locationName,
    required this.dateLostOrFound,
    required this.status,
    required this.imageUrls,
    required this.createdAt,
    this.reporterName,
    this.category,
    this.latitude,
    this.longitude,
  });

  final String id;
  final String userId;
  final String? reporterName;
  final String type; // LOST | FOUND
  final String title;
  final String description;
  final int categoryId;
  final CategoryModel? category;
  final String locationName;
  final double? latitude;
  final double? longitude;
  final DateTime dateLostOrFound;
  final String status; // ACTIVE | CLAIMED | RESOLVED
  final List<String> imageUrls;
  final DateTime createdAt;

  bool get isLost => type == 'LOST';
  bool get isActive => status == 'ACTIVE';

  factory ItemModel.fromJson(Map<String, dynamic> json) {
    final rawImages = json['image_urls'] as List<dynamic>? ?? const [];
    return ItemModel(
      id: json['id']?.toString() ?? '',
      userId: json['user_id']?.toString() ?? '',
      reporterName: json['reporter_name']?.toString(),
      type: json['type']?.toString() ?? 'LOST',
      title: json['title']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      categoryId: (json['category_id'] as num?)?.toInt() ?? 0,
      category: json['category'] is Map<String, dynamic>
          ? CategoryModel.fromJson(json['category'] as Map<String, dynamic>)
          : null,
      locationName: json['location_name']?.toString() ?? '',
      latitude: (json['latitude'] as num?)?.toDouble(),
      longitude: (json['longitude'] as num?)?.toDouble(),
      dateLostOrFound: DateTime.tryParse(
            json['date_lost_or_found']?.toString() ?? '',
          ) ??
          DateTime.now(),
      status: json['status']?.toString() ?? 'ACTIVE',
      imageUrls: rawImages.map((e) => e.toString()).toList(),
      createdAt:
          DateTime.tryParse(json['created_at']?.toString() ?? '') ?? DateTime.now(),
    );
  }
}

class PaginatedItemsResponse {
  const PaginatedItemsResponse({
    required this.items,
    required this.total,
    required this.page,
    required this.limit,
    required this.totalPages,
  });

  final List<ItemModel> items;
  final int total;
  final int page;
  final int limit;
  final int totalPages;

  factory PaginatedItemsResponse.fromJson(Map<String, dynamic> json) {
    final rawItems = json['items'] as List<dynamic>? ?? const [];
    return PaginatedItemsResponse(
      items: rawItems
          .whereType<Map<String, dynamic>>()
          .map(ItemModel.fromJson)
          .toList(),
      total: (json['total'] as num?)?.toInt() ?? 0,
      page: (json['page'] as num?)?.toInt() ?? 1,
      limit: (json['limit'] as num?)?.toInt() ?? 20,
      totalPages: (json['total_pages'] as num?)?.toInt() ?? 0,
    );
  }
}
