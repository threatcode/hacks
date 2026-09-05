[
    {
        "name": "Google URLs",
        "code": "[...document.querySelectorAll('div.r>a:first-child')].map(n=>n.href)",
        "onsuccess": "document.location=document.querySelectorAll('a#pnnext')[0].href;"
    },

    {
        "name": "GitHub Code Results",
        "code": "[...document.querySelectorAll('#code_search_results .f4.text-normal a')].map(n=>n.href)",
        "onsuccess": "document.location=document.querySelectorAll('a.next_page')[0].href;"
    },
]
