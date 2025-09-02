function sendSpreadsheetToBackend() {
  try {
    var sheet = SpreadsheetApp.getActiveSheet();
    var data = sheet.getDataRange().getValues();
    
    if (data.length === 0) {
      throw new Error('No data found in the spreadsheet');
    }
    
    var spreadsheetData = {
      name: SpreadsheetApp.getActiveSpreadsheet().getName(),
      sheets: [{
        name: sheet.getName(),
        data: data
      }]
    };
    
    showStatus('Sending data to backend for processing...');
    
    // Change this to your backend URL (ngrok tunnel)
    var backendUrl = 'https://71daf343dbbc.ngrok-free.app/upload-spreadsheet';
    
    var response = UrlFetchApp.fetch(backendUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'ngrok-skip-browser-warning': 'true',
        'User-Agent': 'GoogleAppsScript/1.0'
      },
      payload: JSON.stringify(spreadsheetData)
    });
    
    if (response.getResponseCode() !== 200) {
      throw new Error('Backend returned error: ' + response.getContentText());
    }
    
    var result = JSON.parse(response.getContentText());
    
    if (result.success && result.processed_data) {
      // Process the results and update the sheet
      updateSheetWithEmails(result.processed_data);
      showStatus('✅ Cold emails generated and added to spreadsheet successfully!');
    } else {
      throw new Error(result.error || 'Unknown error occurred');
    }
    
  } catch (error) {
    console.error('Error:', error);
    showStatus('❌ Error: ' + error.message);
    
    // Show detailed error in a dialog
    var ui = SpreadsheetApp.getUi();
    ui.alert('Error', 'Failed to process spreadsheet: ' + error.message, ui.ButtonSet.OK);
  }
}

function updateSheetWithEmails(processedData) {
  try {
    var sheet = SpreadsheetApp.getActiveSheet();
    var headers = sheet.getRange(1, 1, 1, sheet.getLastColumn()).getValues()[0];
    
    // Find or create "Cold Email" column
    var coldEmailColIndex = -1;
    for (var i = 0; i < headers.length; i++) {
      if (headers[i].toString().toLowerCase().trim() === 'cold email') {
        coldEmailColIndex = i + 1; // Convert to 1-based index
        break;
      }
    }
    
    // If "Cold Email" column doesn't exist, add it
    if (coldEmailColIndex === -1) {
      coldEmailColIndex = headers.length + 1;
      sheet.getRange(1, coldEmailColIndex).setValue('Cold Email');
      
      // Format the header
      var headerRange = sheet.getRange(1, coldEmailColIndex);
      headerRange.setFontWeight('bold');
      headerRange.setBackground('#f0f0f0');
    }
    
    // Process each sheet's results
    for (var sheetIndex = 0; sheetIndex < processedData.sheets.length; sheetIndex++) {
      var processedSheet = processedData.sheets[sheetIndex];
      
      // Update cells with generated emails
      for (var i = 0; i < processedSheet.emails_added.length; i++) {
        var emailResult = processedSheet.emails_added[i];
        var rowIndex = emailResult.row_index + 1; // Convert to 1-based index
        
        if (emailResult.success && emailResult.email) {
          // Set the email in the cold email column
          var emailCell = sheet.getRange(rowIndex, coldEmailColIndex);
          emailCell.setValue(emailResult.email);
          
          // Format the email cell
          emailCell.setWrap(true);
          emailCell.setVerticalAlignment('top');
          
          // Add a subtle background color to indicate it's generated
          emailCell.setBackground('#e8f5e8');
          
        } else {
          // Set error message for failed generation
          var errorMsg = emailResult.error || 'Failed to generate email';
          sheet.getRange(rowIndex, coldEmailColIndex).setValue('Error: ' + errorMsg);
          sheet.getRange(rowIndex, coldEmailColIndex).setBackground('#ffebee');
        }
      }
    }
    
    // Auto-resize the cold email column
    sheet.autoResizeColumn(coldEmailColIndex);
    
    // If the column is too wide, set a max width
    var maxWidth = 400;
    if (sheet.getColumnWidth(coldEmailColIndex) > maxWidth) {
      sheet.setColumnWidth(coldEmailColIndex, maxWidth);
    }
    
    var emailsGenerated = processedData.sheets[0].emails_added.length;
    showStatus('✅ Successfully updated ' + emailsGenerated + ' rows with cold emails!');
    
    // Show success dialog
    var ui = SpreadsheetApp.getUi();
    ui.alert('Success!', 
      'Generated and added ' + emailsGenerated + ' cold emails to your spreadsheet!\n\n' +
      'The emails have been added to the "Cold Email" column with formatting preserved.',
      ui.ButtonSet.OK);
    
  } catch (error) {
    console.error('Error updating sheet:', error);
    showStatus('❌ Error updating sheet: ' + error.message);
  }
}

function showStatus(message) {
  console.log(message);
  
  // Try to update sidebar if it exists
  try {
    var html = HtmlService.createHtmlOutput('<div style="font-family: Arial, sans-serif; padding: 15px; line-height: 1.4;">' + message + '</div>');
    html.setTitle('Cold Email Generator Status');
    SpreadsheetApp.getUi().showSidebar(html);
  } catch (e) {
    // Sidebar might not be open, that's okay
    console.log('Could not show sidebar: ' + e.message);
  }
}

function onOpen() {
  var ui = SpreadsheetApp.getUi();
  ui.createMenu('🔥 Cold Email Generator')
    .addItem('Generate Cold Emails', 'sendSpreadsheetToBackend')
    .addItem('Show Status Panel', 'showSidebar')
    .addItem('Test Backend Connection', 'testBackendConnection')
    .addToUi();
}

function showSidebar() {
  var html = HtmlService.createHtmlOutputFromFile('sidebar')
    .setTitle('Cold Email Generator')
    .setWidth(350);
  SpreadsheetApp.getUi().showSidebar(html);
}

function testBackendConnection() {
  try {
    var response = UrlFetchApp.fetch('https://71daf343dbbc.ngrok-free.app/health', {
      method: 'GET',
      headers: {
        'ngrok-skip-browser-warning': 'true',
        'User-Agent': 'GoogleAppsScript/1.0'
      }
    });
    if (response.getResponseCode() === 200) {
      var result = JSON.parse(response.getContentText());
      var ui = SpreadsheetApp.getUi();
      ui.alert('Connection Test', 
        'Backend is running! ✅\n\n' +
        'Service: ' + result.service + '\n' +
        'Workers: ' + result.workers + '\n' +
        'Files processed: ' + result.files_processed,
        ui.ButtonSet.OK);
    } else {
      throw new Error('Backend returned status: ' + response.getResponseCode());
    }
  } catch (error) {
    var ui = SpreadsheetApp.getUi();
    ui.alert('Connection Test Failed', 
      'Could not connect to backend: ' + error.message + '\n\n' +
      'Make sure your Go server is running and ngrok tunnel is active',
      ui.ButtonSet.OK);
  }
}