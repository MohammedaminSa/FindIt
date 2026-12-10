class ClaimModel {
  const ClaimModel({
    required this.id,
    required this.itemId,
    required this.claimantId,
    required this.proofDescription,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.claimantName,
    this.itemTitle,
  });

  final String id;
  final String itemId;
  final String claimantId;
  final String? claimantName;
  final String? itemTitle;
  final String proofDescription;
  final String status; // PENDING | APPROVED | REJECTED
  final DateTime createdAt;
  final DateTime updatedAt;

  bool get isPending => status == 'PENDING';
  bool get isApproved => status == 'APPROVED';

  factory ClaimModel.fromJson(Map<String, dynamic> json) {
    return ClaimModel(
      id: json['id']?.toString() ?? '',
      itemId: json['item_id']?.toString() ?? '',
      claimantId: json['claimant_id']?.toString() ?? '',
      claimantName: json['claimant_name']?.toString(),
      itemTitle: json['item_title']?.toString(),
      proofDescription: json['proof_description']?.toString() ?? '',
      status: json['status']?.toString() ?? 'PENDING',
      createdAt:
          DateTime.tryParse(json['created_at']?.toString() ?? '') ?? DateTime.now(),
      updatedAt:
          DateTime.tryParse(json['updated_at']?.toString() ?? '') ?? DateTime.now(),
    );
  }
}
