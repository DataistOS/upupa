// upupa_frontend/lib/features/collections/widgets/record_list_item.dart
import 'package:flutter/material.dart';
import '../models/record.dart';
import '../models/collection.dart';

typedef RecordActionCallback = void Function(Record record);

class RecordListItem extends StatelessWidget {
  final Collection collection;
  final Record record;
  final RecordActionCallback onEditTap;
  final RecordActionCallback onDeleteTap;
  final String baseUrl;

  const RecordListItem({
    super.key,
    required this.collection,
    required this.record,
    required this.onEditTap,
    required this.onDeleteTap,
    this.baseUrl = 'http://127.0.0.1:8090/api/v1',
  });

  String safeToString(dynamic value, String defaultValue) {
    if (value == null) return defaultValue;
    if (value is String) return value.isEmpty ? defaultValue : value;
    if (value is num) return value.toString();
    if (value is bool) return value ? 'True' : 'False';
    if (value is DateTime) return value.toString().split(' ').first;
    return defaultValue;
  }

  bool _isImageFile(String pathOrName) {
    final lower = pathOrName.toLowerCase().split('?').first;
    return lower.endsWith('.png') ||
        lower.endsWith('.jpg') ||
        lower.endsWith('.jpeg') ||
        lower.endsWith('.gif') ||
        lower.endsWith('.webp');
  }

  String? _findFirstImageFilename() {
    for (final field in collection.schema) {
      if (field.type == 'file') {
        final raw = record.data[field.name];
        if (raw is String && raw.isNotEmpty && _isImageFile(raw)) {
          return raw;
        }
        if (raw is List && raw.isNotEmpty) {
          final first = raw.first;
          if (first is String && first.isNotEmpty && _isImageFile(first)) {
            return first;
          }
        }
      }
    }
    return null;
  }

  String _thumbUrl(String file) {
    final cleanBase = baseUrl.endsWith('/')
        ? baseUrl.substring(0, baseUrl.length - 1)
        : baseUrl;
    final cleanFile = file.startsWith('/') ? file.substring(1) : file;
    return '$cleanBase/files/$cleanFile?w=96&h=96';
  }

  @override
  Widget build(BuildContext context) {
    final titleField = collection.schema.isNotEmpty
        ? collection.schema.firstWhere(
            (f) => f.type == 'string',
            orElse: () => collection.schema.first,
          )
        : null;

    final List<Widget> subtitleWidgets = titleField != null
        ? collection.schema
              .where((f) => f.name != titleField.name && f.name != 'id')
              .take(2)
              .map<Widget>((field) {
                final value = record.data[field.name];
                final displayValue = safeToString(value, 'N/A');

                return Text(
                  '${field.name[0].toUpperCase() + field.name.substring(1)}: $displayValue',
                  style: Theme.of(context).textTheme.bodySmall,
                );
              })
              .toList()
        : <Widget>[];

    subtitleWidgets.addAll([
      Text(
        'Created: ${safeToString(record.created, 'N/A')}',
        style: Theme.of(context).textTheme.bodySmall,
      ),
      Text(
        'Updated: ${safeToString(record.updated, 'N/A')}',
        style: Theme.of(context).textTheme.bodySmall,
      ),
    ]);

    final titleValue = titleField != null
        ? safeToString(
            record.data[titleField.name],
            'Record ID: ${record.id.substring(0, 8)}...',
          )
        : 'Record ID: ${record.id.substring(0, 8)}...';

    final imageFile = _findFirstImageFilename();

    return ListTile(
      leading: imageFile != null
          ? ClipRRect(
              borderRadius: BorderRadius.circular(6),
              child: Image.network(
                _thumbUrl(imageFile),
                width: 48,
                height: 48,
                fit: BoxFit.cover,
                errorBuilder: (_, __, ___) =>
                    const Icon(Icons.image_not_supported),
              ),
            )
          : null,
      title: Text(
        titleValue,
        style: const TextStyle(fontWeight: FontWeight.bold),
      ),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: subtitleWidgets,
      ),
      onTap: () => onEditTap(record),
      trailing: IconButton(
        icon: const Icon(Icons.delete, color: Colors.red),
        onPressed: () => onDeleteTap(record),
        tooltip: 'Delete Record',
      ),
    );
  }
}
