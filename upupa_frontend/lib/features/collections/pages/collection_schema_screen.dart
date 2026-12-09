// upupa_frontend/lib/features/collections/pages/collection_schema_screen.dart
import 'dart:developer';
import 'package:flutter/material.dart';

import '../models/collection.dart';
import '../models/collection_index.dart';
import '../models/field.dart';
import '../services/collection_service.dart';
import '../widgets/add_field_dialog.dart';
import '../widgets/schema_field_tile.dart';

class CollectionSchemaScreen extends StatefulWidget {
  final Collection collection;
  final VoidCallback onUpdate;

  const CollectionSchemaScreen({
    super.key,
    required this.collection,
    required this.onUpdate,
  });

  @override
  State<CollectionSchemaScreen> createState() => _CollectionSchemaScreenState();
}

class _CollectionSchemaScreenState extends State<CollectionSchemaScreen>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;
  late List<Field> _fields;
  late List<CollectionIndex> _indexes;
  late CollectionService _service;
  bool _isSaving = false;
  List<Collection> _allCollections = [];

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    _tabController.addListener(() {
      if (mounted) setState(() {});
    });
    _fields = List.from(widget.collection.schema);
    _indexes = List.from(widget.collection.indexes);
    _service = CollectionService(widget.collection.name);
    _loadCollections();
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  Future<void> _loadCollections() async {
    try {
      final collections = await CollectionService.getCollections();
      if (!mounted) return;
      setState(() {
        _allCollections = collections;
      });
    } catch (e) {
      log('Error loading collections for schema: $e');
    }
  }

  void _onFieldAdded(Field newField) {
    if (!mounted) return;
    setState(() {
      _fields.add(newField);
    });
  }

  void _deleteField(int index) {
    if (!mounted) return;
    showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Confirm Deletion'),
        content: Text(
          'Are you sure you want to delete the field "${_fields[index].name}"?',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('Delete', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    ).then((confirmed) {
      if (confirmed == true) {
        final removedName = _fields[index].name;
        setState(() {
          _fields.removeAt(index);
          _indexes = _indexes
              .map(
                (idx) => CollectionIndex(
                  name: idx.name,
                  fields: idx.fields.where((f) => f != removedName).toList(),
                  unique: idx.unique,
                ),
              )
              .where((idx) => idx.fields.isNotEmpty)
              .toList();
        });
      }
    });
  }

  void _showAddFieldDialog() {
    showGeneralDialog<Field>(
      context: context,
      barrierDismissible: true,
      barrierLabel: 'Close',
      transitionDuration: const Duration(milliseconds: 250),
      pageBuilder: (context, animation, secondaryAnimation) {
        return AddFieldDialog(
          existingFields: _fields,
          availableCollections: _allCollections,
        );
      },
      transitionBuilder: (context, animation, secondaryAnimation, child) {
        return SlideTransition(
          position:
              Tween<Offset>(
                begin: const Offset(1.0, 0.0),
                end: Offset.zero,
              ).animate(
                CurvedAnimation(parent: animation, curve: Curves.easeOutCubic),
              ),
          child: child,
        );
      },
    ).then((newField) {
      if (newField != null) {
        _onFieldAdded(newField);
      }
    });
  }

  void _showAddIndexDialog() {
    final availableFieldNames = _fields.map((f) => f.name).toList();
    if (availableFieldNames.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Add at least one field before creating an index.'),
          backgroundColor: Colors.orange,
        ),
      );
      return;
    }

    final nameController = TextEditingController();
    final selectedFields = <String>{availableFieldNames.first};
    bool isUnique = false;

    showDialog<CollectionIndex>(
      context: context,
      builder: (context) {
        return StatefulBuilder(
          builder: (context, setDialogState) {
            return AlertDialog(
              title: const Text('Add Index'),
              content: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    TextField(
                      controller: nameController,
                      decoration: const InputDecoration(
                        labelText: 'Index Name (optional)',
                        hintText: 'e.g. idx_email_unique',
                      ),
                    ),
                    const SizedBox(height: 12),
                    const Text(
                      'Indexed Fields:',
                      style: TextStyle(fontWeight: FontWeight.bold),
                    ),
                    const SizedBox(height: 6),
                    ...availableFieldNames.map((fieldName) {
                      final checked = selectedFields.contains(fieldName);
                      return CheckboxListTile(
                        dense: true,
                        contentPadding: EdgeInsets.zero,
                        title: Text(fieldName),
                        value: checked,
                        onChanged: (val) {
                          setDialogState(() {
                            if (val == true) {
                              selectedFields.add(fieldName);
                            } else if (selectedFields.length > 1) {
                              selectedFields.remove(fieldName);
                            }
                          });
                        },
                      );
                    }),
                    CheckboxListTile(
                      dense: true,
                      contentPadding: EdgeInsets.zero,
                      title: const Text('Unique Index'),
                      value: isUnique,
                      onChanged: (val) {
                        setDialogState(() {
                          isUnique = val ?? false;
                        });
                      },
                    ),
                  ],
                ),
              ),
              actions: [
                TextButton(
                  onPressed: () => Navigator.of(context).pop(),
                  child: const Text('Cancel'),
                ),
                ElevatedButton(
                  onPressed: selectedFields.isEmpty
                      ? null
                      : () {
                          final fieldsList = selectedFields.toList();
                          final rawName = nameController.text.trim();
                          final computedName = rawName.isNotEmpty
                              ? rawName
                              : '${widget.collection.name}_${fieldsList.join('_')}';
                          Navigator.of(context).pop(
                            CollectionIndex(
                              name: computedName,
                              fields: fieldsList,
                              unique: isUnique,
                            ),
                          );
                        },
                  child: const Text('Add'),
                ),
              ],
            );
          },
        );
      },
    ).then((newIndex) {
      if (newIndex != null && mounted) {
        setState(() {
          _indexes.add(newIndex);
        });
      }
    });
  }

  void _deleteIndex(int index) {
    if (!mounted) return;
    setState(() {
      _indexes.removeAt(index);
    });
  }

  void _saveSchema() async {
    if (_isSaving) return;

    if (!mounted) return;
    setState(() {
      _isSaving = true;
    });

    try {
      await _service.updateCollectionSchema(_fields);
      await _service.updateCollectionIndexes(_indexes);

      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Schema and indexes updated successfully!'),
          backgroundColor: Colors.green,
        ),
      );
      widget.onUpdate();
    } catch (e) {
      log('Schema update error: $e');
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(e.toString()), backgroundColor: Colors.red),
      );
    } finally {
      if (mounted) {
        setState(() {
          _isSaving = false;
        });
      }
    }
  }

  Widget _buildFieldsTab() {
    return ListView.builder(
      itemCount: _fields.length,
      itemBuilder: (context, index) {
        final field = _fields[index];
        return SchemaFieldTile(
          field: field,
          onDelete: () => _deleteField(index),
        );
      },
    );
  }

  Widget _buildIndexesTab() {
    if (_indexes.isEmpty) {
      return const Center(
        child: Text(
          'No indexes defined yet. Tap + to add an index.',
          style: TextStyle(fontStyle: FontStyle.italic),
        ),
      );
    }

    return ListView.builder(
      itemCount: _indexes.length,
      itemBuilder: (context, index) {
        final idx = _indexes[index];
        return ListTile(
          leading: Icon(
            idx.unique ? Icons.key : Icons.bolt,
            color: idx.unique ? Colors.amber : Colors.blue,
          ),
          title: Text(idx.name.isNotEmpty ? idx.name : idx.fields.join(', ')),
          subtitle: Text(
            'Fields: (${idx.fields.join(', ')}) • ${idx.unique ? 'UNIQUE' : 'INDEX'}',
          ),
          trailing: IconButton(
            icon: const Icon(Icons.delete_outline, color: Colors.red),
            onPressed: () => _deleteIndex(index),
          ),
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final isIndexesTab = _tabController.index == 1;

    return Scaffold(
      appBar: AppBar(
        title: Text('${widget.collection.name} Schema'),
        bottom: TabBar(
          controller: _tabController,
          tabs: [
            Tab(text: 'Fields (${_fields.length})'),
            Tab(text: 'Indexes (${_indexes.length})'),
          ],
        ),
        actions: [
          _isSaving
              ? const Center(
                  child: Padding(
                    padding: EdgeInsets.all(16.0),
                    child: SizedBox(
                      height: 20,
                      width: 20,
                      child: CircularProgressIndicator(
                        color: Colors.white,
                        strokeWidth: 2,
                      ),
                    ),
                  ),
                )
              : IconButton(
                  icon: const Icon(Icons.save),
                  onPressed: widget.collection.system || _isSaving
                      ? null
                      : _saveSchema,
                ),
        ],
      ),
      body: widget.collection.system
          ? const Center(
              child: Text(
                'Cannot modify the schema of system collections.',
                style: TextStyle(fontStyle: FontStyle.italic),
              ),
            )
          : TabBarView(
              controller: _tabController,
              children: [_buildFieldsTab(), _buildIndexesTab()],
            ),
      floatingActionButton: widget.collection.system
          ? null
          : FloatingActionButton(
              onPressed: isIndexesTab
                  ? _showAddIndexDialog
                  : _showAddFieldDialog,
              tooltip: isIndexesTab ? 'Add Index' : 'Add Field',
              child: const Icon(Icons.add),
            ),
    );
  }
}
