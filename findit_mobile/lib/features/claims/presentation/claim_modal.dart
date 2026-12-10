import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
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
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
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
      padding: EdgeInsets.fromLTRB(20, 20, 20, 20 + bottomInset),
      child: Form(
        key: _formKey,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              'Claim "${widget.itemTitle}"',
              style: Theme.of(context)
                  .textTheme
                  .titleLarge
                  ?.copyWith(fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 6),
            const Text(
              'Describe identifying details only the owner would know (e.g., lock screen photo, serial digits, unique scratches, contents).',
              style: TextStyle(color: Color(0xFF64748B), fontSize: 13),
            ),
            const SizedBox(height: 16),
            if (_error != null) ...[
              Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: const Color(0xFFFEF2F2),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Text(
                  _error!,
                  style: const TextStyle(color: Color(0xFFB91C1C), fontSize: 13),
                ),
              ),
              const SizedBox(height: 12),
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
            const SizedBox(height: 16),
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
