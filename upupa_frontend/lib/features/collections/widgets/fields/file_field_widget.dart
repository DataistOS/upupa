// upupa_frontend/lib/features/collections/widgets/fields/file_field_widget.dart
import 'package:flutter/material.dart';
import 'base_field_widget.dart';

class FileFieldWidget extends StatelessWidget {
  final String name;
  final bool required;
  final String fileName;
  final bool isUploading;
  final VoidCallback onUploadPressed;
  final String baseUrl;

  const FileFieldWidget({
    super.key,
    required this.name,
    required this.required,
    required this.fileName,
    required this.isUploading,
    required this.onUploadPressed,
    this.baseUrl = 'http://127.0.0.1:8090/api/v1',
  });

  bool _isImageFile(String pathOrName) {
    final lower = pathOrName.toLowerCase().split('?').first;
    return lower.endsWith('.png') ||
        lower.endsWith('.jpg') ||
        lower.endsWith('.jpeg') ||
        lower.endsWith('.gif') ||
        lower.endsWith('.webp');
  }

  String _thumbnailUrl(String file) {
    final cleanBase = baseUrl.endsWith('/')
        ? baseUrl.substring(0, baseUrl.length - 1)
        : baseUrl;
    final cleanFile = file.startsWith('/') ? file.substring(1) : file;
    return '$cleanBase/files/$cleanFile?thumb=1';
  }

  @override
  Widget build(BuildContext context) {
    final hasFile = fileName.isNotEmpty;
    final showThumb = hasFile && _isImageFile(fileName);

    return BaseFieldLayout(
      label: name,
      required: required,
      child: InputDecorator(
        decoration: InputDecoration(
          labelText: name,
          suffixText: required ? '*' : '',
          border: const OutlineInputBorder(),
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            if (showThumb) ...[
              ClipRRect(
                borderRadius: BorderRadius.circular(6),
                child: Image.network(
                  _thumbnailUrl(fileName),
                  width: 44,
                  height: 44,
                  fit: BoxFit.cover,
                  errorBuilder: (_, __, ___) => const SizedBox(
                    width: 44,
                    height: 44,
                    child: Icon(Icons.broken_image, size: 22),
                  ),
                ),
              ),
              const SizedBox(width: 12),
            ],
            Expanded(
              child: Text(
                hasFile ? fileName : 'No file selected',
                overflow: TextOverflow.ellipsis,
                style: TextStyle(color: hasFile ? Colors.black : Colors.grey),
              ),
            ),
            const SizedBox(width: 8),
            ElevatedButton.icon(
              onPressed: isUploading ? null : onUploadPressed,
              icon: isUploading
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.upload_file, size: 16),
              label: const Text('Upload'),
            ),
          ],
        ),
      ),
    );
  }
}
