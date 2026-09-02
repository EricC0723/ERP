import React, { useState, useEffect } from 'react';
import toast from 'react-hot-toast';
import request from '../utils/request';

export default function SalesOrders() {
  const [orders, setOrders] = useState([]);
  const [products, setProducts] = useState([]);
  const [loading, setLoading] = useState(true);
  
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [customerName, setCustomerName] = useState('');
  
  // Dynamic state for multiple order items
  const [orderItems, setOrderItems] = useState([
    { ProductID: '', Quantity: 1 }
  ]);

  // We will fetch products for the dropdown, and orders for the table
  const fetchData = async () => {
    try {
      setLoading(true);
      const productsRes = await request.get('/api/products');
      setProducts(productsRes.data || []);
      
      // Note: We will build this GET API in the backend next!
      // const ordersRes = await request.get('/api/sales-orders');
      // setOrders(ordersRes.data || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  // Handle dynamic form changes
  const handleItemChange = (index, field, value) => {
    const newItems = [...orderItems];
    newItems[index][field] = value;
    setOrderItems(newItems);
  };

  const handleAddItem = () => {
    setOrderItems([...orderItems, { ProductID: '', Quantity: 1 }]);
  };

  const handleRemoveItem = (index) => {
    const newItems = orderItems.filter((_, i) => i !== index);
    setOrderItems(newItems);
  };

  // Submit the order
  const handleCreateOrder = async (e) => {
    e.preventDefault();
    
    // Validate: Make sure all selected items have a product and quantity > 0
    const validItems = orderItems.filter(item => item.ProductID !== '' && item.Quantity > 0);
    
    if (validItems.length === 0) {
      toast.error('Please add at least one valid product to the order.');
      return;
    }

    try {
      const payload = {
        customer_name: customerName,
        // Convert ProductID to integer for the Go backend
        items: validItems.map(item => ({
          ProductID: parseInt(item.ProductID),
          Quantity: parseInt(item.Quantity)
        }))
      };

      await request.post('/api/sales-orders', payload);
      
      toast.success('Sales Order created successfully!');
      
      // Reset form
      setIsModalOpen(false);
      setCustomerName('');
      setOrderItems([{ ProductID: '', Quantity: 1 }]);
      fetchData();
      
    } catch (err) {
      console.error(err);
      // request.js interceptor will handle the error toast
    }
  };

  return (
    <div className="bg-white p-6 rounded-xl shadow-sm border border-slate-100 relative">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Sales Orders</h1>
        <button 
          onClick={() => setIsModalOpen(true)}
          className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium transition shadow-sm shadow-blue-200"
        >
          + Create Order
        </button>
      </div>

      {loading ? (
        <div className="text-center py-10 text-slate-500">Loading data...</div>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead>
              <tr className="bg-slate-50 border-b border-slate-200 text-slate-600 text-sm">
                <th className="py-3 px-4 font-semibold">Order No.</th>
                <th className="py-3 px-4 font-semibold">Customer</th>
                <th className="py-3 px-4 font-semibold">Total Amount</th>
                <th className="py-3 px-4 font-semibold">Status</th>
              </tr>
            </thead>
            <tbody>
              {orders.length === 0 ? (
                <tr>
                  <td colSpan="4" className="text-center py-8 text-slate-500">
                    No orders found. Click "Create Order" to make one!
                  </td>
                </tr>
              ) : (
                orders.map((order) => (
                  <tr key={order.ID} className="border-b border-slate-100 hover:bg-slate-50">
                    <td className="py-3 px-4 font-mono text-blue-600">{order.order_number}</td>
                    <td className="py-3 px-4 font-medium">{order.customer_name}</td>
                    <td className="py-3 px-4 text-green-600 font-medium">¥ {order.total_amount?.toFixed(2)}</td>
                    <td className="py-3 px-4">
                      <span className="bg-yellow-100 text-yellow-800 px-2 py-1 rounded-full text-xs font-medium uppercase tracking-wider">
                        {order.status}
                      </span>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* Create Order Modal */}
      {isModalOpen && (
        <div className="fixed inset-0 bg-slate-900/50 z-50 flex items-center justify-center p-4">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-2xl overflow-hidden max-h-[90vh] flex flex-col">
            <div className="px-6 py-4 border-b border-slate-100 flex justify-between items-center">
              <h2 className="text-lg font-bold text-slate-800">Create New Sales Order</h2>
              <button onClick={() => setIsModalOpen(false)} className="text-slate-400 hover:text-slate-600">✕</button>
            </div>
            
            <form onSubmit={handleCreateOrder} className="p-6 flex-1 overflow-y-auto space-y-6">
              {/* Customer Name */}
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Customer Name</label>
                <input
                  type="text"
                  required
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-blue-500"
                  value={customerName}
                  onChange={e => setCustomerName(e.target.value)}
                  placeholder="e.g., John Doe or Tech Corp"
                />
              </div>

              {/* Dynamic Order Items */}
              <div>
                <div className="flex justify-between items-center mb-2">
                  <label className="block text-sm font-medium text-slate-700">Order Items</label>
                  <button 
                    type="button" 
                    onClick={handleAddItem}
                    className="text-sm text-blue-600 hover:text-blue-700 font-medium"
                  >
                    + Add Another Product
                  </button>
                </div>
                
                <div className="space-y-3">
                  {orderItems.map((item, index) => (
                    <div key={index} className="flex gap-3 items-start bg-slate-50 p-3 rounded-lg border border-slate-100">
                      <div className="flex-1">
                        <select
                          required
                          className="w-full px-3 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-blue-500 bg-white"
                          value={item.ProductID}
                          onChange={e => handleItemChange(index, 'ProductID', e.target.value)}
                        >
                          <option value="" disabled>Select a product...</option>
                          {products.map(p => (
                            <option key={p.ID} value={p.ID}>
                              {p.name} (Stock: {p.stock})
                            </option>
                          ))}
                        </select>
                      </div>
                      <div className="w-24">
                        <input
                          type="number"
                          min="1"
                          required
                          className="w-full px-3 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-blue-500"
                          value={item.Quantity}
                          onChange={e => handleItemChange(index, 'Quantity', e.target.value)}
                          placeholder="Qty"
                        />
                      </div>
                      {orderItems.length > 1 && (
                        <button
                          type="button"
                          onClick={() => handleRemoveItem(index)}
                          className="p-2 text-red-500 hover:bg-red-50 rounded-lg transition"
                        >
                          ✕
                        </button>
                      )}
                    </div>
                  ))}
                </div>
              </div>

              {/* Action Buttons */}
              <div className="pt-4 flex justify-end gap-3 border-t border-slate-100 mt-6">
                <button
                  type="button"
                  onClick={() => setIsModalOpen(false)}
                  className="px-4 py-2 text-slate-600 bg-slate-100 hover:bg-slate-200 rounded-lg transition text-sm font-medium"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-2 text-white bg-blue-600 hover:bg-blue-700 rounded-lg transition text-sm font-medium"
                >
                  Create Order
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}