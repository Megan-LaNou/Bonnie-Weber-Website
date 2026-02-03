# Bar BK Leatherworks Website

A professional single-page website for Bar BK Leatherworks, showcasing custom embroidered patches, biker leathers, horse equipment, and laser engraving services.

## 🎯 Features

- **Responsive Design**: Works seamlessly on desktop, tablet, and mobile devices
- **Single-Page Layout**: Easy navigation with smooth scrolling
- **Services Showcase**: Detailed sections for all service offerings
- **Image Gallery**: Filterable gallery by category (Patches, Leathers, Horse Equipment, Laser Engraving)
- **Contact Form**: Easy-to-use contact form with validation
- **Social Media Integration**: Links to Facebook and Instagram
- **Modern UI/UX**: Clean, professional design with animations

## 📁 File Structure

```
Bonnie-Weber-Website/
├── index.html          # Main HTML file
├── styles.css          # All styling
├── script.js           # JavaScript functionality
├── README.md           # This file
└── images/             # Image directory
    ├── hero-background.jpg
    ├── patches-placeholder.jpg
    ├── repairs-placeholder.jpg
    ├── leathers-placeholder.jpg
    ├── horse-equipment-placeholder.jpg
    ├── laser-engraving-placeholder.jpg
    ├── about-placeholder.jpg
    └── gallery/        # Gallery images
        ├── patch-1.jpg
        ├── patch-2.jpg
        ├── patch-3.jpg
        ├── leather-1.jpg
        ├── leather-2.jpg
        ├── leather-3.jpg
        ├── horse-1.jpg
        ├── horse-2.jpg
        ├── horse-3.jpg
        ├── laser-1.jpg
        ├── laser-2.jpg
        └── laser-3.jpg
```

## 🖼️ Image Requirements

You'll need to add the following images to make the website complete:

### Main Images (place in `/images/` folder):
1. **hero-background.jpg** - Background for the hero section (1920x1080px recommended)
2. **patches-placeholder.jpg** - Custom patches service image
3. **repairs-placeholder.jpg** - Sewing repairs service image
4. **leathers-placeholder.jpg** - Biker leathers service image
5. **horse-equipment-placeholder.jpg** - Horse equipment service image
6. **laser-engraving-placeholder.jpg** - Laser engraving service image
7. **about-placeholder.jpg** - About section image (800x600px recommended)

### Gallery Images (place in `/images/gallery/` folder):
- **patch-1.jpg, patch-2.jpg, patch-3.jpg** - Custom patch examples
- **leather-1.jpg, leather-2.jpg, leather-3.jpg** - Leather work examples
- **horse-1.jpg, horse-2.jpg, horse-3.jpg** - Horse equipment examples
- **laser-1.jpg, laser-2.jpg, laser-3.jpg** - Laser engraving examples

**Recommended dimensions**: 800x600px for gallery images

## 🚀 Getting Started

1. **Open the website**: Simply open `index.html` in a web browser
2. **Add images**: Place your product images in the appropriate directories
3. **Update contact info**: 
   - Edit phone number in `index.html` (search for `+1234567890`)
   - Edit email address (search for `info@barbkleatherworks.com`)
4. **Update social media links**: Edit Facebook and Instagram URLs in the About section

## 📝 Customization Guide

### Changing Contact Information
In `index.html`, update:
- Phone: Search for `tel:+1234567890` and replace all instances
- Email: Search for `info@barbkleatherworks.com` and replace all instances

### Updating Social Media Links
In `index.html`, find the social links section and update:
- Facebook: `https://www.facebook.com/barbkleatherworks`
- Instagram: `https://www.instagram.com/barbkleatherworks`

### Changing Colors
In `styles.css`, modify the CSS variables at the top:
```css
:root {
    --primary-color: #8B4513;      /* Main brown color */
    --secondary-color: #D2691E;    /* Secondary brown */
    --accent-color: #CD853F;       /* Accent color */
    --dark-color: #2C1810;         /* Dark brown */
    --light-color: #F5E6D3;        /* Light background */
}
```

### Adding More Gallery Images
1. Add images to `/images/gallery/`
2. In `index.html`, duplicate a gallery item and update:
   - `src` attribute with your image filename
   - `data-category` attribute (patches, leathers, horse, or laser)
   - `alt` attribute with description
   - Update the overlay title

## 🔧 Form Integration

The contact form is currently set up with client-side validation. To make it functional:

1. **Using a Form Service** (easiest):
   - Sign up for FormSpree, Netlify Forms, or similar
   - Add their form action URL to the form element

2. **Using Your Own Backend**:
   - Uncomment the fetch code in `script.js`
   - Create a backend endpoint at `/api/contact`
   - Handle form submissions server-side

3. **Using Email Service**:
   - Use EmailJS or similar service
   - Follow their integration guide in `script.js`

## 📱 Browser Support

- Chrome (latest)
- Firefox (latest)
- Safari (latest)
- Edge (latest)
- Mobile browsers (iOS Safari, Chrome Mobile)

## 🎨 Design Features

- **Typography**: Montserrat for headings, Open Sans for body text
- **Color Scheme**: Warm browns and earth tones reflecting leather craftsmanship
- **Responsive Breakpoints**: 968px (tablets), 600px (mobile)
- **Animations**: Fade-in effects, hover states, smooth scrolling
- **Accessibility**: Proper heading structure, alt text, ARIA labels

## 📞 Next Steps

1. ✅ Add your product images
2. ✅ Update contact information and location details
3. ✅ Update social media links with correct URLs
4. ✅ Set up form submission (see Form Integration section)
5. ✅ Test on multiple devices
6. ✅ Deploy to web hosting service

## 🌐 Deployment Options

- **GitHub Pages** (free): Push to GitHub and enable Pages
- **Netlify** (free): Drag and drop deployment
- **Vercel** (free): Connect GitHub repo
- **Traditional hosting**: Upload via FTP to your web host

## 📄 License

This website is created for Bar BK Leatherworks. All rights reserved.

---

**Created**: January 2026  
**Owner**: Bonnie Weber  
**Location**: Thorp, Wisconsin