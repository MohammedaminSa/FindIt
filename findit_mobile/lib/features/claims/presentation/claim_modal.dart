import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import 'claims_provider.dart';

/// Shows a bottom sheet modal allowing a user to submit ownership proof for an item.
Future<bool> showClaimItemModal(
  BuildContext context, {
  required String itemId,
  required String itemTitle,
}) async {
  final result = await showModalBottomSheet<bool>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    backgroundColor: Colors.white,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
    ),
    builder: (_) => _ClaimItemSheet(itemId: itemId, itemTitle: itemTitle),
  );
  return result ?? false;
}

class _ClaimItemSheet extends ConsumerStatefulWidget {
  const _ClaimItemSheet({required this.itemId, required this.itemTitle});

  final String itemId;
  final String itemTitle;

  @override
  ConsumerState<_ClaimItemSheet> createState() => _ClaimItemSheetState();
}

class _ClaimItemSheetState extends ConsumerState<_ClaimItemSheet> {
  final _formKey = GlobalKey<FormState>();
  final _proofCtrl = TextEditingController();
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    _proofCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    setState(() {
      _submitting = true;
      _error = null;
    });

    try {
      await ref.read(claimRepositoryProvider).submitClaim(
            itemId: widget.itemId,
            proofDescription: _proofCtrl.text,
          );
      ref.invalidate(myClaimsProvider);
      if (mounted) {
        Navigator.of(context).pop(true);
      }
    } on ApiException catch (e) {
      setState(() {
        _submitting = false;
        _error = e.message;
      });
    } catch (_) {
      setState(() {
        _submitting = false;
        _error = 'Failed to submit claim. Please try again.';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final bottomInset = MediaQuery.of(context).viewInsets.bottom;

    return Padding(
      padding: EdgeInsets.fromLTRB(24, 14, 24, 24 + bottomInset),
      child: Form(
        key: _formKey,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(
              child: Container(
                width: 40,
                height: 4,
                decoration: BoxDecoration(
                  color: AppTheme.borderColor,
                  borderRadius: BorderRadius.circular(999),
                ),
              ),
            ),
            const SizedBox(height: 18),
            Row(
              children: [
                Container(
                  width: 40,
                  height: 40,
                  decoration: BoxDecoration(
                    color: AppTheme.primarySoft,
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: const Icon(
                    Icons.verified_user_outlined,
                    color: AppTheme.primaryColor,
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    'Claim "${widget.itemTitle}"',
                    style: Theme.of(context).textTheme.titleLarge?.copyWith(
                          fontWeight: FontWeight.w800,
                          color: AppTheme.inkColor,
                        ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 10),
            const Text(
              'Describe identifying details only the owner would know (e.g., lock screen photo, serial digits, unique scratches, contents).',
              style: TextStyle(
                color: AppTheme.mutedColor,
                fontSize: 13,
                height: 1.4,
              ),
            ),
            const SizedBox(height: 16),
            if (_error != null) ...[
              AppErrorBanner(message: _error!),
              const SizedBox(height: 14),
            ],
            TextFormField(
              controller: _proofCtrl,
              maxLines: 4,
              decoration: const InputDecoration(
                labelText: 'Proof of Ownership',
                hintText: 'Enter specific identifying details...',
                alignLabelWithHint: true,
              ),
              validator: (v) {
                if (v == null || v.trim().length < 5) {
                  return 'Please enter at least 5 characters of proof';
                }
                return null;
              },
            ),
            const SizedBox(height: 18),
            ElevatedButton(
              onPressed: _submitting ? null : _submit,
              child: _submitting
                  ? const SizedBox(
                      height: 20,
                      width: 20,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: Colors.white,
                      ),
                    )
                  : const Text('Submit Ownership Claim'),
            ),
          ],
        ),
      ),
    );
  }
}
