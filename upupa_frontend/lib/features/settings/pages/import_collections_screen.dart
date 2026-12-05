// upupa_frontend/lib/features/settings/pages/import_collections_screen.dart
import 'dart:convert';
import 'package:flutter/material.dart';
import '../services/collection_transfer_service.dart';

class ImportCollectionsScreen extends StatefulWidget {
  const ImportCollectionsScreen({super.key});

  @override
  State<ImportCollectionsScreen> createState() =>
      _ImportCollectionsScreenState();
}

class _ImportCollectionsScreenState extends State<ImportCollectionsScreen> {
  final CollectionTransferService _transferService =
      CollectionTransferService();
  final TextEditingController _jsonController = TextEditingController();

  bool _submitting = false;
  bool _deleteMissing = false;
  String? _error;
  Map<String, dynamic>? _summary;

  @override
  void dispose() {
    _jsonController.dispose();
    super.dispose();
  }

  List<dynamic> _parseCollectionsFromInput() {
    final raw = _jsonController.text.trim();
    if (raw.isEmpty) {
      throw Exception('لطفاً JSON شِما را وارد کنید.');
    }

    final decoded = jsonDecode(raw);
    if (decoded is Map<String, dynamic> &&
        decoded['collections'] is List<dynamic>) {
      return decoded['collections'] as List<dynamic>;
    }
    if (decoded is List<dynamic>) {
      return decoded;
    }

    throw Exception(
      'فرمت JSON معتبر نیست؛ انتظار {"collections": [...]} یا [...] می‌رود.',
    );
  }

  Future<void> _submit({required bool dryRun}) async {
    setState(() {
      _submitting = true;
      _error = null;
      _summary = null;
    });

    try {
      final collectionsList = _parseCollectionsFromInput();
      final result = await _transferService.importCollections(
        collections: collectionsList,
        dryRun: dryRun,
        deleteMissing: _deleteMissing,
      );

      setState(() {
        _summary = result;
        _submitting = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _submitting = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Import Collections')),
      body: Padding(
        padding: const EdgeInsets.all(16.0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            CheckboxListTile(
              contentPadding: EdgeInsets.zero,
              title: const Text('Delete missing non-system collections'),
              value: _deleteMissing,
              onChanged: (val) {
                setState(() {
                  _deleteMissing = val ?? false;
                });
              },
            ),
            const SizedBox(height: 8),
            Expanded(
              child: TextField(
                controller: _jsonController,
                maxLines: null,
                expands: true,
                style: const TextStyle(fontFamily: 'monospace', fontSize: 13),
                decoration: const InputDecoration(
                  border: OutlineInputBorder(),
                  hintText: 'JSON خروجی Export را اینجا پیست کنید...',
                ),
              ),
            ),
            const SizedBox(height: 12),
            if (_error != null)
              Padding(
                padding: const EdgeInsets.only(bottom: 8.0),
                child: Text(
                  _error!,
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ),
            Row(
              children: [
                OutlinedButton.icon(
                  onPressed: _submitting ? null : () => _submit(dryRun: true),
                  icon: const Icon(Icons.visibility),
                  label: const Text('Dry Run (Preview)'),
                ),
                const SizedBox(width: 12),
                ElevatedButton.icon(
                  onPressed: _submitting ? null : () => _submit(dryRun: false),
                  icon: const Icon(Icons.download),
                  label: Text(
                    _submitting ? 'Importing...' : 'Import Collections',
                  ),
                ),
              ],
            ),
            if (_summary != null) ...[
              const SizedBox(height: 16),
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(12.0),
                  child: SelectableText(
                    const JsonEncoder.withIndent('  ').convert(_summary),
                    style: const TextStyle(
                      fontFamily: 'monospace',
                      fontSize: 13,
                    ),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
