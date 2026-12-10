import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:findit_mobile/core/network/api_client.dart';
import 'package:findit_mobile/core/providers/core_providers.dart';
import 'package:findit_mobile/core/storage/token_storage.dart';
import 'package:findit_mobile/features/auth/domain/user_model.dart';
import 'package:findit_mobile/features/items/domain/item_models.dart';
import 'package:findit_mobile/features/claims/domain/claim_model.dart';
import 'package:findit_mobile/features/messaging/domain/message_models.dart';
import 'package:findit_mobile/main.dart';

void main() {
  test('Domain models parse backend JSON cleanly', () {
    final user = UserModel.fromJson({
      'id': 'u-1',
      'name': 'Alice',
      'email': 'alice@example.com',
    });
    expect(user.id, 'u-1');
    expect(user.name, 'Alice');

    final paginated = PaginatedItemsResponse.fromJson({
      'items': [
        {
          'id': 'i-1',
          'user_id': 'u-1',
          'type': 'LOST',
          'title': 'Lost iPhone 14',
          'description': 'Black case',
          'category_id': 1,
          'location_name': 'Library',
          'date_lost_or_found': '2026-11-16T10:00:00Z',
          'status': 'ACTIVE',
          'image_urls': ['/uploads/phone.jpg'],
          'created_at': '2026-11-16T10:00:00Z',
        },
      ],
      'total': 1,
      'page': 1,
      'limit': 20,
      'total_pages': 1,
    });
    expect(paginated.items.length, 1);
    expect(paginated.items.first.isLost, true);
    expect(paginated.items.first.imageUrls.first, '/uploads/phone.jpg');

    final claim = ClaimModel.fromJson({
      'id': 'c-1',
      'item_id': 'i-1',
      'claimant_id': 'u-2',
      'proof_description': 'Lock screen photo',
      'status': 'PENDING',
      'created_at': '2026-11-16T11:00:00Z',
      'updated_at': '2026-11-16T11:00:00Z',
    });
    expect(claim.isPending, true);

    final notifRes = NotificationListResponse.fromJson({
      'notifications': [
        {
          'id': 'n-1',
          'user_id': 'u-1',
          'type': 'CLAIM_SUBMITTED',
          'title': 'New Claim',
          'content': 'Review proof',
          'is_read': false,
          'created_at': '2026-11-16T11:00:00Z',
        },
      ],
      'unread_count': 1,
    });
    expect(notifRes.unreadCount, 1);
    expect(notifRes.notifications.first.title, 'New Claim');
  });

  testWidgets('Unauthenticated launch redirects to LoginScreen and signs in', (
    WidgetTester tester,
  ) async {
    final storage = MemoryTokenStorage();
    final mockClient = MockClient((request) async {
      if (request.url.path.endsWith('/auth/login')) {
        return http.Response(
          jsonEncode({
            'token': 'mock-jwt-token',
            'user': {
              'id': 'u-1',
              'name': 'Alice',
              'email': 'alice@example.com',
            },
          }),
          200,
        );
      }
      if (request.url.path.endsWith('/categories')) {
        return http.Response(
          jsonEncode([
            {'id': 1, 'name': 'Electronics', 'icon': 'devices'},
          ]),
          200,
        );
      }
      if (request.url.path.endsWith('/items')) {
        return http.Response(
          jsonEncode({
            'items': [],
            'total': 0,
            'page': 1,
            'limit': 20,
            'total_pages': 0,
          }),
          200,
        );
      }
      if (request.url.path.endsWith('/notifications')) {
        return http.Response(
          jsonEncode({'notifications': [], 'unread_count': 0}),
          200,
        );
      }
      return http.Response('{}', 200);
    });

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          tokenStorageProvider.overrideWithValue(storage),
          apiClientProvider.overrideWithValue(
            ApiClient(tokenStorage: storage, httpClient: mockClient),
          ),
        ],
        child: const FindItApp(),
      ),
    );

    await tester.pumpAndSettle();

    expect(find.text('Welcome back to FindIt'), findsOneWidget);
    expect(find.text('Sign In'), findsOneWidget);

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Email Address'),
      'alice@example.com',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Password'),
      'password123',
    );
    await tester.tap(find.widgetWithText(ElevatedButton, 'Sign In'));
    await tester.pumpAndSettle();

    expect(find.text('FindIt'), findsOneWidget);
    expect(find.text('No matching items found'), findsOneWidget);
  });
}
