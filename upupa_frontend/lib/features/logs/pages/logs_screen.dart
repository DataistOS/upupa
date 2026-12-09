// upupa_frontend/lib/features/logs/pages/logs_screen.dart
import 'package:flutter/material.dart';
import '../models/request_log.dart';
import '../services/log_service.dart';
import '../widgets/log_chart_widget.dart';

class LogsScreen extends StatefulWidget {
  const LogsScreen({super.key});

  @override
  State<LogsScreen> createState() => _LogsScreenState();
}

class _LogsScreenState extends State<LogsScreen> {
  List<RequestLog> _logs = [];
  bool _isInitialLoading = true;
  bool _isRefreshing = false;
  String? _errorMessage;

  @override
  void initState() {
    super.initState();
    _fetchLogs(initial: true);
  }

  Future<void> _fetchLogs({bool initial = false}) async {
    setState(() {
      if (initial) {
        _isInitialLoading = true;
      } else {
        _isRefreshing = true;
      }
      _errorMessage = null;
    });

    try {
      final fetchedLogs = await LogService.getLogs();
      if (!mounted) return;
      setState(() {
        _logs = fetchedLogs;
        _isInitialLoading = false;
        _isRefreshing = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _errorMessage = e.toString();
        _isInitialLoading = false;
        _isRefreshing = false;
      });
    }
  }

  Color _getStatusBgColor(int status) {
    if (status >= 200 && status < 300) {
      return Colors.green.shade100;
    } else if (status >= 400 && status < 500) {
      return Colors.orange.shade100;
    } else if (status >= 500) {
      return Colors.red.shade100;
    }
    return Colors.grey.shade100;
  }

  Color _getStatusTextColor(int status) {
    if (status >= 200 && status < 300) {
      return Colors.green.shade800;
    } else if (status >= 400 && status < 500) {
      return Colors.orange.shade800;
    } else if (status >= 500) {
      return Colors.red.shade800;
    }
    return Colors.grey.shade800;
  }

  Color _getMethodColor(String method) {
    switch (method.toUpperCase()) {
      case 'GET':
        return Colors.blue;
      case 'POST':
        return Colors.green;
      case 'PUT':
      case 'PATCH':
        return Colors.orange;
      case 'DELETE':
        return Colors.red;
      default:
        return Colors.grey;
    }
  }

  Widget _buildMethodBadge(String method) {
    final color = _getMethodColor(method);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(4),
      ),
      child: Text(
        method.toUpperCase(),
        style: TextStyle(
          color: color,
          fontWeight: FontWeight.bold,
          fontSize: 12,
        ),
      ),
    );
  }

  Widget _buildStatusBadge(int status) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: _getStatusBgColor(status),
        borderRadius: BorderRadius.circular(4),
      ),
      child: Text(
        status.toString(),
        style: TextStyle(
          color: _getStatusTextColor(status),
          fontWeight: FontWeight.bold,
          fontSize: 12,
        ),
      ),
    );
  }

  Widget _buildLoadingView() {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const SizedBox(
            width: 32,
            height: 32,
            child: CircularProgressIndicator(strokeWidth: 2.8),
          ),
          const SizedBox(height: 14),
          Text(
            'Loading request logs...',
            style: TextStyle(
              color: Colors.grey.shade600,
              fontSize: 13,
              fontWeight: FontWeight.w500,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildErrorView(String message) {
    return Center(
      child: Container(
        padding: const EdgeInsets.all(24),
        constraints: const BoxConstraints(maxWidth: 460),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: Colors.red.shade200),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.error_outline, color: Colors.red.shade600, size: 36),
            const SizedBox(height: 10),
            const Text(
              'Failed to load request logs',
              style: TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.bold,
                color: Color(0xFF374151),
              ),
            ),
            const SizedBox(height: 6),
            Text(
              message,
              textAlign: TextAlign.center,
              style: TextStyle(color: Colors.red.shade700, fontSize: 12.5),
            ),
            const SizedBox(height: 16),
            ElevatedButton.icon(
              onPressed: () => _fetchLogs(initial: true),
              icon: const Icon(Icons.refresh, size: 18),
              label: const Text('Retry'),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildLogsTable(List<RequestLog> items) {
    return Expanded(
      child: Container(
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: Colors.grey.shade300),
        ),
        child: ListView(
          scrollDirection: Axis.vertical,
          children: [
            SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: DataTable(
                headingRowColor: WidgetStateProperty.all(Colors.grey.shade50),
                columns: const [
                  DataColumn(label: Text('Method')),
                  DataColumn(label: Text('URL')),
                  DataColumn(label: Text('Referer')),
                  DataColumn(label: Text('User IP')),
                  DataColumn(label: Text('Status')),
                  DataColumn(label: Text('Created')),
                ],
                rows: items.map((log) {
                  final formattedDate = log.createdAt
                      .toLocal()
                      .toString()
                      .split('.')
                      .first;
                  return DataRow(
                    cells: [
                      DataCell(_buildMethodBadge(log.method)),
                      DataCell(
                        Text(
                          log.url,
                          style: const TextStyle(fontWeight: FontWeight.w500),
                        ),
                      ),
                      DataCell(Text(log.referer)),
                      DataCell(Text(log.ip)),
                      DataCell(_buildStatusBadge(log.status)),
                      DataCell(
                        Text(
                          formattedDate,
                          style: const TextStyle(color: Colors.grey),
                        ),
                      ),
                    ],
                  );
                }).toList(),
              ),
            ),
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: const Color(0xFFF3F4F6),
      appBar: AppBar(
        title: const Text('Request logs'),
        backgroundColor: Colors.white,
        foregroundColor: const Color(0xFF374151),
        elevation: 1,
        actions: [
          IconButton(
            icon: _isRefreshing
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.refresh),
            tooltip: 'Refresh logs',
            onPressed: _isRefreshing ? null : () => _fetchLogs(initial: false),
          ),
        ],
        bottom: _isRefreshing
            ? const PreferredSize(
                preferredSize: Size.fromHeight(2),
                child: LinearProgressIndicator(minHeight: 2),
              )
            : null,
      ),
      body: Padding(
        padding: const EdgeInsets.all(24.0),
        child: _isInitialLoading
            ? _buildLoadingView()
            : (_errorMessage != null && _logs.isEmpty)
            ? _buildErrorView(_errorMessage!)
            : _logs.isEmpty
            ? const Center(
                child: Text(
                  'No request logs found.',
                  style: TextStyle(color: Colors.grey),
                ),
              )
            : Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  LogChartWidget(logs: _logs),
                  const SizedBox(height: 20),
                  _buildLogsTable(_logs),
                ],
              ),
      ),
    );
  }
}
