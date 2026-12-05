// upupa_frontend/lib/features/settings/pages/export_collections_screen.dart
import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';
import '../services/collection_transfer_service.dart';

class ExportCollectionsScreen extends StatefulWidget {
  const ExportCollectionsScreen({super.key});

  @override
  State<ExportCollectionsScreen> createState() =>
      _ExportCollectionsScreenState();
}

class _ExportCollectionsScreenState extends State<ExportCollectionsScreen> {
  final CollectionTransferService _transferService =
      CollectionTransferService();

  bool _loadingCollections = true;
  bool _exporting = false;
  String? _error;

  List<String> _collectionNames = [];
  final Set<String> _selectedNames = {};
  String _exportedJson = '';

  @override
  void initState() {
    super.initState();
    _loadCollections();
  }

  Future<void> _loadCollections() async {
    setState(() {
      _loadingCollections = true;
      _error = null;
    });

    try {
      final prefs = await SharedPreferences.getInstance();
      final token = prefs.getString('auth_token');
      final uri = Uri.parse('http://127.0.0.1:8090/api/v1/collections');
      final res = await http.get(
        uri,
        headers: {
          if (token != null && token.isNotEmpty)
            'Authorization': 'Bearer $token',
        },
      );

      if (res.statusCode != 200) {
        throw Exception('Failed to load collections (${res.statusCode})');
      }

      final List<dynamic> list = jsonDecode(res.body) as List<dynamic>;
      final names = <String>[];
      for (final item in list) {
        if (item is Map<String, dynamic>) {
          final isSystem = item['system'] == true;
          final name = item['name']?.toString() ?? '';
          if (!isSystem && name.isNotEmpty) {
            names.add(name);
          }
        }
      }

      setState(() {
        _collectionNames = names;
        _selectedNames
          ..clear()
          ..addAll(names);
        _loadingCollections = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _loadingCollections = false;
      });
    }
  }

  Future<void> _runExport() async {
    setState(() {
      _exporting = true;
      _error = null;
    });

    try {
      final bundle = await _transferService.exportCollections(
        names: _selectedNames.toList(),
      );
      const encoder = JsonEncoder.withIndent('  ');
      setState(() {
        _exportedJson = encoder.convert(bundle);
        _exporting = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _exporting = false;
      });
    }
  }

  void _copyJson() {
    if (_exportedJson.isEmpty) return;
    Clipboard.setData(ClipboardData(text: _exportedJson));
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(const SnackBar(content: Text('JSON کپی شد')));
  }

  @override
  Widget build(BuildContext context) {
    final allSelected =
        _collectionNames.isNotEmpty &&
        _selectedNames.length == _collectionNames.length;

    return Scaffold(
      appBar: AppBar(title: const Text('Export Collections')),
      body: _loadingCollections
          ? const Center(child: CircularProgressIndicator())
          : Padding(
              padding: const EdgeInsets.all(16.0),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: 260,
                    child: Card(
                      child: Padding(
                        padding: const EdgeInsets.all(12.0),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            CheckboxListTile(
                              title: const Text('Select all'),
                              value: allSelected,
                              onChanged: (checked) {
                                setState(() {
                                  if (checked == true) {
                                    _selectedNames
                                      ..clear()
                                      ..addAll(_collectionNames);
                                  } else {
                                    _selectedNames.clear();
                                  }
                                });
                              },
                            ),
                            const Divider(),
                            Expanded(
                              child: ListView.builder(
                                itemCount: _collectionNames.length,
                                itemBuilder: (context, index) {
                                  final name = _collectionNames[index];
                                  final checked = _selectedNames.contains(name);
                                  return CheckboxListTile(
                                    title: Text(name),
                                    value: checked,
                                    onChanged: (val) {
                                      setState(() {
                                        if (val == true) {
                                          _selectedNames.add(name);
                                        } else {
                                          _selectedNames.remove(name);
                                        }
                                      });
                                    },
                                  );
                                },
                              ),
                            ),
                            const SizedBox(height: 8),
                            ElevatedButton.icon(
                              onPressed: _exporting || _selectedNames.isEmpty
                                  ? null
                                  : _runExport,
                              icon: const Icon(Icons.upload_file),
                              label: Text(
                                _exporting ? 'Exporting...' : 'Export JSON',
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(width: 16),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (_error != null)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 8.0),
                            child: Text(
                              _error!,
                              style: TextStyle(
                                color: Theme.of(context).colorScheme.error,
                              ),
                            ),
                          ),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.spaceBetween,
                          children: [
                            const Text(
                              'Exported Schema JSON',
                              style: TextStyle(fontWeight: FontWeight.bold),
                            ),
                            IconButton(
                              onPressed: _exportedJson.isEmpty
                                  ? null
                                  : _copyJson,
                              icon: const Icon(Icons.copy),
                              tooltip: 'Copy JSON',
                            ),
                          ],
                        ),
                        const SizedBox(height: 8),
                        Expanded(
                          child: Container(
                            padding: const EdgeInsets.all(12),
                            decoration: BoxDecoration(
                              color: Colors.grey.shade900,
                              borderRadius: BorderRadius.circular(8),
                            ),
                            child: SingleChildScrollView(
                              child: SelectableText(
                                _exportedJson.isEmpty
                                    ? 'کالکشن‌ها را انتخاب کنید و روی Export JSON بزنید.'
                                    : _exportedJson,
                                style: const TextStyle(
                                  fontFamily: 'monospace',
                                  color: Colors.white,
                                  fontSize: 13,
                                ),
                              ),
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
    );
  }
}
