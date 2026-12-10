import '../../../core/network/api_client.dart';
import '../domain/claim_model.dart';

class ClaimRepository {
  ClaimRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<ClaimModel> submitClaim({
    required String itemId,
    required String proofDescription,
  }) async {
    final json = await _apiClient.post(
      '/items/$itemId/claims',
      body: {'proof_description': proofDescription.trim()},
    ) as Map<String, dynamic>;
    return ClaimModel.fromJson(json);
  }

  Future<List<ClaimModel>> getItemClaims(String itemId) async {
    final data = await _apiClient.get('/items/$itemId/claims') as List<dynamic>;
    return data
        .whereType<Map<String, dynamic>>()
        .map(ClaimModel.fromJson)
        .toList();
  }

  Future<List<ClaimModel>> getMyClaims() async {
    final data = await _apiClient.get('/claims/me') as List<dynamic>;
    return data
        .whereType<Map<String, dynamic>>()
        .map(ClaimModel.fromJson)
        .toList();
  }

  Future<ClaimModel> updateClaimStatus({
    required String claimId,
    required String status,
  }) async {
    final json = await _apiClient.patch(
      '/claims/$claimId/status',
      body: {'status': status},
    ) as Map<String, dynamic>;
    return ClaimModel.fromJson(json);
  }
}
