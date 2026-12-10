import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/providers/core_providers.dart';
import '../data/claim_repository.dart';
import '../domain/claim_model.dart';

final claimRepositoryProvider = Provider<ClaimRepository>((ref) {
  return ClaimRepository(ref.watch(apiClientProvider));
});

final itemClaimsProvider =
    FutureProvider.family<List<ClaimModel>, String>((ref, itemId) async {
  return ref.watch(claimRepositoryProvider).getItemClaims(itemId);
});

final myClaimsProvider = FutureProvider<List<ClaimModel>>((ref) async {
  return ref.watch(claimRepositoryProvider).getMyClaims();
});
