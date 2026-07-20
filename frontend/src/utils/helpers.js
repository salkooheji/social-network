export function formatDate(dateString) {
    const options = { year: 'numeric', month: 'long', day: 'numeric' };
    return new Date(dateString).toLocaleDateString(undefined, options);
  }
  
  export function truncate(text, length = 100) {
    return text.length > length ? text.substring(0, length) + '...' : text;
  }