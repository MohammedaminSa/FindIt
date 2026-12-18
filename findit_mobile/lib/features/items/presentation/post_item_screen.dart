import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:image_picker/image_picker.dart';
import 'package:intl/intl.dart';

import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import 'items_provider.dart';

class PostItemScreen extends ConsumerStatefulWidget {
  const PostItemScreen({super.key});

  @override
  ConsumerState<PostItemScreen> createState() => _PostItemScreenState();
}

class _PostItemScreenState extends ConsumerState<PostItemScreen> {
  final _formKey = GlobalKey<FormState>();
  final _titleCtrl = TextEditingController();
  final _descCtrl = TextEditingController();
  final _locationCtrl = TextEditingController();
  final _latCtrl = TextEditingController();
  final _lonCtrl = TextEditingController();
  final _picker = ImagePicker();

  int _currentStep = 0;
  String _type = 'LOST';
  int? _categoryId;
  DateTime _selectedDate = DateTime.now();
  final List<XFile> _pickedImages = [];
  bool _submitting = false;
  String? _statusMessage;
  String? _errorMessage;

  @override
  void dispose() {
    _titleCtrl.dispose();
    _descCtrl.dispose();
    _locationCtrl.dispose();
    _latCtrl.dispose();
    _lonCtrl.dispose();
    super.dispose();
  }

  Future<void> _pickImage(ImageSource source) async {
    if (_pickedImages.length >= 5) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Maximum 5 images allowed per item')),
      );
      return;
    }

    final file = await _picker.pickImage(
      source: source,
      maxWidth: 1600,
      imageQuality: 85,
    );
    if (file != null) {
      setState(() => _pickedImages.add(file));
    }
  }

  Future<void> _pickDate() async {
    final date = await showDatePicker(
      context: context,
      initialDate: _selectedDate,
      firstDate: DateTime(2020),
      lastDate: DateTime.now(),
    );
    if (date != null) {
      setState(() {
        _selectedDate = DateTime(
          date.year,
          date.month,
          date.day,
          _selectedDate.hour,
          _selectedDate.minute,
        );
      });
    }
  }

  void _nextStep() {
    if (_currentStep == 0) {
      if (_titleCtrl.text.trim().length < 3 ||
          _descCtrl.text.trim().length < 5) {
        _formKey.currentState?.validate();
        return;
      }
      setState(() => _currentStep = 1);
    } else if (_currentStep == 1) {
      if (_locationCtrl.text.trim().length < 2) {
        _formKey.currentState?.validate();
        return;
      }
      setState(() => _currentStep = 2);
    } else {
      _submit();
    }
  }

  Future<void> _submit() async {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    if (_categoryId == null) {
      setState(() => _errorMessage = 'Please select a category.');
      return;
    }

    setState(() {
      _submitting = true;
      _errorMessage = null;
      _statusMessage = _pickedImages.isNotEmpty
          ? 'Uploading ${_pickedImages.length} image(s)...'
          : 'Publishing report...';
    });

    try {
      final repo = ref.read(itemRepositoryProvider);
      var imageUrls = <String>[];
      if (_pickedImages.isNotEmpty) {
        imageUrls = await repo.uploadImages(
          _pickedImages.map((f) => f.path).toList(),
        );
      }

      setState(() => _statusMessage = 'Saving item details...');
      final lat = double.tryParse(_latCtrl.text.trim());
      final lon = double.tryParse(_lonCtrl.text.trim());

      final created = await repo.createItem(
        type: _type,
        title: _titleCtrl.text,
        description: _descCtrl.text,
        categoryId: _categoryId!,
        locationName: _locationCtrl.text,
        latitude: lat,
        longitude: lon,
        dateLostOrFound: _selectedDate,
        imageUrls: imageUrls,
      );

      ref.invalidate(itemsFeedProvider);
      ref.invalidate(myItemsProvider);

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Item posted successfully!')),
        );
        context.go('/items/${created.id}');
      }
    } on ApiException catch (e) {
      setState(() {
        _submitting = false;
        _statusMessage = null;
        _errorMessage = e.message;
      });
    } catch (_) {
      setState(() {
        _submitting = false;
        _statusMessage = null;
        _errorMessage = 'Failed to submit item. Check connection and retry.';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final categoriesAsync = ref.watch(categoriesProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Report Lost / Found Item'),
        bottom: const PreferredSize(
          preferredSize: Size.fromHeight(1),
          child: Divider(height: 1),
        ),
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 20, 16, 36),
        child: ResponsiveCenter(
          maxWidth: 680,
          child: Form(
            key: _formKey,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _StepIndicator(
                  currentStep: _currentStep,
                  onTapStep: (step) => setState(() => _currentStep = step),
                ),
                const SizedBox(height: 18),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(22),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (_currentStep == 0) ...[
                          const Text(
                            'What are you reporting?',
                            style: TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.w700,
                              color: AppTheme.inkColor,
                            ),
                          ),
                          const SizedBox(height: 12),
                          Row(
                            children: [
                              Expanded(
                                child: _TypeChoiceCard(
                                  label: 'I Lost It',
                                  subtitle: 'Looking for an item',
                                  icon: Icons.search_off_rounded,
                                  color: AppTheme.lostColor,
                                  selected: _type == 'LOST',
                                  onTap: () => setState(() => _type = 'LOST'),
                                ),
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: _TypeChoiceCard(
                                  label: 'I Found It',
                                  subtitle: 'Help return an item',
                                  icon: Icons.volunteer_activism_outlined,
                                  color: AppTheme.foundColor,
                                  selected: _type == 'FOUND',
                                  onTap: () => setState(() => _type = 'FOUND'),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 18),
                          TextFormField(
                            controller: _titleCtrl,
                            decoration: const InputDecoration(
                              labelText: 'Item Title',
                              hintText: 'e.g., Black Leather Wallet',
                            ),
                            validator: (v) => (v == null || v.trim().length < 3)
                                ? 'Title must be at least 3 characters'
                                : null,
                          ),
                          const SizedBox(height: 14),
                          TextFormField(
                            controller: _descCtrl,
                            maxLines: 4,
                            decoration: const InputDecoration(
                              labelText: 'Description',
                              hintText: 'Color, brand, distinguishing marks...',
                              alignLabelWithHint: true,
                            ),
                            validator: (v) => (v == null || v.trim().length < 5)
                                ? 'Description must be at least 5 characters'
                                : null,
                          ),
                        ],
                        if (_currentStep == 1) ...[
                          const Text(
                            'Category, Location & Date',
                            style: TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.w700,
                              color: AppTheme.inkColor,
                            ),
                          ),
                          const SizedBox(height: 14),
                          categoriesAsync.when(
                            data: (categories) {
                              _categoryId ??= categories.isNotEmpty
                                  ? categories.first.id
                                  : null;
                              return DropdownButtonFormField<int>(
                                initialValue: _categoryId,
                                decoration: const InputDecoration(
                                  labelText: 'Category',
                                  prefixIcon: Icon(Icons.category_outlined),
                                ),
                                items: categories
                                    .map(
                                      (c) => DropdownMenuItem(
                                        value: c.id,
                                        child: Text(c.name),
                                      ),
                                    )
                                    .toList(),
                                onChanged: (val) =>
                                    setState(() => _categoryId = val),
                              );
                            },
                            loading: () => const LinearProgressIndicator(),
                            error: (_, _) => const AppErrorBanner(
                              message: 'Could not load categories',
                            ),
                          ),
                          const SizedBox(height: 14),
                          TextFormField(
                            controller: _locationCtrl,
                            decoration: const InputDecoration(
                              labelText: 'Location Name',
                              hintText: 'e.g., Central Park North Gate',
                              prefixIcon: Icon(Icons.location_on_outlined),
                            ),
                            validator: (v) => (v == null || v.trim().length < 2)
                                ? 'Enter a location name'
                                : null,
                          ),
                          const SizedBox(height: 14),
                          Row(
                            children: [
                              Expanded(
                                child: TextFormField(
                                  controller: _latCtrl,
                                  keyboardType:
                                      const TextInputType.numberWithOptions(
                                    signed: true,
                                    decimal: true,
                                  ),
                                  decoration: const InputDecoration(
                                    labelText: 'Latitude (optional)',
                                  ),
                                ),
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: TextFormField(
                                  controller: _lonCtrl,
                                  keyboardType:
                                      const TextInputType.numberWithOptions(
                                    signed: true,
                                    decimal: true,
                                  ),
                                  decoration: const InputDecoration(
                                    labelText: 'Longitude (optional)',
                                  ),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 14),
                          Container(
                            decoration: BoxDecoration(
                              color: AppTheme.surfaceTint,
                              borderRadius: BorderRadius.circular(14),
                              border: Border.all(color: AppTheme.borderColor),
                            ),
                            child: ListTile(
                              leading: const Icon(
                                Icons.calendar_today_outlined,
                                color: AppTheme.primaryColor,
                              ),
                              title: const Text(
                                'Date Lost / Found',
                                style: TextStyle(
                                  fontSize: 13,
                                  color: AppTheme.mutedColor,
                                ),
                              ),
                              subtitle: Text(
                                DateFormat.yMMMd().format(_selectedDate),
                                style: const TextStyle(
                                  fontWeight: FontWeight.w700,
                                  color: AppTheme.inkColor,
                                ),
                              ),
                              trailing: TextButton(
                                onPressed: _pickDate,
                                child: const Text('Change'),
                              ),
                            ),
                          ),
                        ],
                        if (_currentStep == 2) ...[
                          const Text(
                            'Add Photos (Optional)',
                            style: TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.w700,
                              color: AppTheme.inkColor,
                            ),
                          ),
                          const SizedBox(height: 4),
                          const Text(
                            'Upload up to 5 clear photos to help others recognize the item.',
                            style: TextStyle(
                              fontSize: 13,
                              color: AppTheme.mutedColor,
                            ),
                          ),
                          const SizedBox(height: 16),
                          Row(
                            children: [
                              Expanded(
                                child: OutlinedButton.icon(
                                  onPressed: () =>
                                      _pickImage(ImageSource.gallery),
                                  icon:
                                      const Icon(Icons.photo_library_outlined),
                                  label: const Text('Gallery'),
                                ),
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: OutlinedButton.icon(
                                  onPressed: () =>
                                      _pickImage(ImageSource.camera),
                                  icon: const Icon(Icons.camera_alt_outlined),
                                  label: const Text('Camera'),
                                ),
                              ),
                            ],
                          ),
                          if (_pickedImages.isNotEmpty) ...[
                            const SizedBox(height: 16),
                            Wrap(
                              spacing: 10,
                              runSpacing: 10,
                              children:
                                  List.generate(_pickedImages.length, (i) {
                                final file = _pickedImages[i];
                                return Stack(
                                  children: [
                                    ClipRRect(
                                      borderRadius: BorderRadius.circular(12),
                                      child: kIsWeb
                                          ? Image.network(
                                              file.path,
                                              width: 84,
                                              height: 84,
                                              fit: BoxFit.cover,
                                              errorBuilder: (_, _, _) =>
                                                  Container(
                                                width: 84,
                                                height: 84,
                                                color:
                                                    const Color(0xFFE2E8F0),
                                                child: const Icon(Icons.image),
                                              ),
                                            )
                                          : Image.file(
                                              File(file.path),
                                              width: 84,
                                              height: 84,
                                              fit: BoxFit.cover,
                                            ),
                                    ),
                                    Positioned(
                                      top: 4,
                                      right: 4,
                                      child: GestureDetector(
                                        onTap: () => setState(
                                            () => _pickedImages.removeAt(i)),
                                        child: const CircleAvatar(
                                          radius: 11,
                                          backgroundColor: Colors.black54,
                                          child: Icon(
                                            Icons.close,
                                            size: 13,
                                            color: Colors.white,
                                          ),
                                        ),
                                      ),
                                    ),
                                  ],
                                );
                              }),
                            ),
                          ],
                        ],
                        if (_statusMessage != null) ...[
                          const SizedBox(height: 16),
                          Row(
                            children: [
                              const SizedBox(
                                width: 16,
                                height: 16,
                                child:
                                    CircularProgressIndicator(strokeWidth: 2),
                              ),
                              const SizedBox(width: 10),
                              Text(
                                _statusMessage!,
                                style: const TextStyle(
                                  color: AppTheme.primaryColor,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                            ],
                          ),
                        ],
                        if (_errorMessage != null) ...[
                          const SizedBox(height: 16),
                          AppErrorBanner(message: _errorMessage!),
                        ],
                        const SizedBox(height: 24),
                        Row(
                          children: [
                            if (_currentStep > 0) ...[
                              OutlinedButton(
                                onPressed: _submitting
                                    ? null
                                    : () => setState(() => _currentStep -= 1),
                                child: const Text('Back'),
                              ),
                              const SizedBox(width: 12),
                            ],
                            Expanded(
                              child: ElevatedButton(
                                onPressed: _submitting ? null : _nextStep,
                                child: _submitting && _currentStep == 2
                                    ? const SizedBox(
                                        height: 20,
                                        width: 20,
                                        child: CircularProgressIndicator(
                                          strokeWidth: 2,
                                          color: Colors.white,
                                        ),
                                      )
                                    : Text(
                                        _currentStep == 2
                                            ? 'Publish Item'
                                            : 'Continue',
                                      ),
                              ),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _StepIndicator extends StatelessWidget {
  const _StepIndicator({
    required this.currentStep,
    required this.onTapStep,
  });

  final int currentStep;
  final ValueChanged<int> onTapStep;

  static const _labels = ['Details', 'Location', 'Photos'];

  @override
  Widget build(BuildContext context) {
    return Row(
      children: List.generate(_labels.length, (i) {
        final active = i == currentStep;
        final done = i < currentStep;
        return Expanded(
          child: GestureDetector(
            onTap: () => onTapStep(i),
            child: Padding(
              padding: EdgeInsets.only(right: i < _labels.length - 1 ? 8 : 0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Container(
                    height: 5,
                    decoration: BoxDecoration(
                      color: active || done
                          ? AppTheme.primaryColor
                          : AppTheme.borderColor,
                      borderRadius: BorderRadius.circular(999),
                    ),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    '${i + 1}. ${_labels[i]}',
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: active ? FontWeight.w700 : FontWeight.w500,
                      color: active ? AppTheme.primaryColor : AppTheme.mutedColor,
                    ),
                  ),
                ],
              ),
            ),
          ),
        );
      }),
    );
  }
}

class _TypeChoiceCard extends StatelessWidget {
  const _TypeChoiceCard({
    required this.label,
    required this.subtitle,
    required this.icon,
    required this.color,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final String subtitle;
  final IconData icon;
  final Color color;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(14),
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 160),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: selected ? color.withValues(alpha: 0.08) : AppTheme.surfaceTint,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(
            color: selected ? color : AppTheme.borderColor,
            width: selected ? 1.8 : 1,
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(icon, color: selected ? color : AppTheme.mutedColor, size: 22),
            const SizedBox(height: 8),
            Text(
              label,
              style: TextStyle(
                fontWeight: FontWeight.w700,
                fontSize: 14,
                color: selected ? color : AppTheme.inkColor,
              ),
            ),
            const SizedBox(height: 2),
            Text(
              subtitle,
              style: const TextStyle(fontSize: 11, color: AppTheme.mutedColor),
            ),
          ],
        ),
      ),
    );
  }
}
